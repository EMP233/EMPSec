package multiagent

import (
	"context"
	"sync"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"go.uber.org/zap"
)

// gracefulShutdownWrapupInstruction 在逼近迭代上限时注入一次，要求模型产出阶段性成果而非被硬掐断。
// 输出结构与 agents/summarizer.md 的「阶段摘要」一致，便于协调者直接复用。
const gracefulShutdownWrapupInstruction = `【迭代上限临近 · 收尾引导】
你已接近本次任务允许的最大迭代次数，本轮起不再发起任何新的工具调用或探测动作。请立即基于已有证据产出阶段性收尾交付，严格按以下五段输出：

1. 【已确认事实】逐条列出，并附证据来源；明确区分「事实」与「推测」。
2. 【阶段性结论】只写有证据支撑的结论，不得把未验证内容写成结论。
3. 【未完成清单】尚未验证的假设、尚未覆盖的资产、被跳过或失败的步骤及原因；本段不得省略。
4. 【建议下一步】最小可执行的后续动作，以及所需的前置事实。
5. 【待落库条目】若有值得沉淀的事实，给出 fact_key 建议与摘要；由协调者按平台写入流程处理。

约束：不得新增证据中未出现的目标、资产或漏洞；不得改写原始证据；不得因追求报告完整而抹去失败步骤。`

// agenticGracefulShutdownMiddleware 在每次 agent run 内统计模型调用次数，
// 逼近 MaxIterations 的最后 N 轮注入一次收尾引导，并隐藏工具列表，让模型只能给出文本收尾。
// leadN <= 0 时完全不介入（不计数、不改 state），行为与改动前逐字一致。
type agenticGracefulShutdownMiddleware struct {
	*adk.TypedBaseChatModelAgentMiddleware[*schema.AgenticMessage]

	logger        *zap.Logger
	phase         string
	maxIterations int
	leadN         int

	mu       sync.Mutex
	calls    int
	injected bool
}

func newAgenticGracefulShutdownMiddleware(
	logger *zap.Logger,
	phase string,
	maxIterations int,
	leadN int,
) adk.TypedChatModelAgentMiddleware[*schema.AgenticMessage] {
	return &agenticGracefulShutdownMiddleware{
		TypedBaseChatModelAgentMiddleware: &adk.TypedBaseChatModelAgentMiddleware[*schema.AgenticMessage]{},
		logger:                            logger,
		phase:                             phase,
		maxIterations:                     maxIterations,
		leadN:                             leadN,
	}
}

// BeforeAgent 在每个 agent run 开始时重置计数，保证阈值只针对本次运行。
func (m *agenticGracefulShutdownMiddleware) BeforeAgent(
	ctx context.Context,
	runCtx *adk.ChatModelAgentContext,
) (context.Context, *adk.ChatModelAgentContext, error) {
	if m == nil || m.leadN <= 0 || m.maxIterations <= 0 {
		return ctx, runCtx, nil
	}
	m.mu.Lock()
	m.calls = 0
	m.injected = false
	m.mu.Unlock()
	return ctx, runCtx, nil
}

func (m *agenticGracefulShutdownMiddleware) BeforeModelRewriteState(
	ctx context.Context,
	state *adk.TypedChatModelAgentState[*schema.AgenticMessage],
	mc *adk.TypedModelContext[*schema.AgenticMessage],
) (context.Context, *adk.TypedChatModelAgentState[*schema.AgenticMessage], error) {
	_ = mc
	if m == nil || state == nil || m.leadN <= 0 || m.maxIterations <= 0 {
		return ctx, state, nil
	}

	startAt := m.maxIterations - m.leadN
	if startAt < 1 {
		startAt = 1
	}

	m.mu.Lock()
	m.calls++
	shouldInject := !m.injected && m.calls >= startAt
	if shouldInject {
		m.injected = true
	}
	alreadyInjected := m.injected
	call := m.calls
	m.mu.Unlock()

	ns := *state
	if shouldInject {
		msgs := make([]*schema.AgenticMessage, 0, len(state.Messages)+1)
		msgs = append(msgs, state.Messages...)
		msgs = append(msgs, &schema.AgenticMessage{
			Role: schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{
				schema.NewContentBlock(&schema.UserInputText{Text: gracefulShutdownWrapupInstruction}),
			},
		})
		ns.Messages = msgs
		if m.logger != nil {
			m.logger.Info("graceful shutdown wrapup injected",
				zap.String("phase", m.phase),
				zap.Int("modelCall", call),
				zap.Int("maxIterations", m.maxIterations),
				zap.Int("leadIterations", m.leadN))
		}
	}
	// 收尾引导注入后持续隐藏工具定义，避免后续轮次再发起新的探测动作。
	// 硬上限仍由 Eino ADK 自身保留：模型不配合时依旧会触发原有迭代上限错误链路。
	if alreadyInjected {
		ns.ToolInfos = nil
		ns.DeferredToolInfos = nil
	}
	return ctx, &ns, nil
}
