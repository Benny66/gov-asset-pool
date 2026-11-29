// Package noticecat 定义站内消息分类与「消息类型 → 分类」映射的单一真相。
//
// services（发送消息 / 列表筛选 / 角标口径）与 database（启动回填历史消息）都从这里取，
// 避免两处各写一份映射造成「新消息按新口径、历史消息按旧口径」的静默漂移（design D11）。
// 该包不依赖任何业务层，故不会引入循环引用。
package noticecat

// 消息分类（写入 notices.category）
const (
	Todo   = "todo"   // 待办通知
	Result = "result" // 审批结果
	Sign   = "sign"   // 签收提醒
)

// 消息类型（services 的 NoticeType* 常量引用此处，保证发送与回填同源）
const (
	TypeTransferSubmitted = "transfer_submitted"
	TypeTransferApproved  = "transfer_approved"
	TypeTransferRejected  = "transfer_rejected"
	TypePendingSign       = "pending_sign"
	TypePoolAudited       = "pool_audited"
	TypeTransferSigned    = "transfer_signed"
)

// ByType 消息类型映射分类；未知类型统一兜底为 result，不报错。
func ByType(noticeType string) string {
	switch noticeType {
	case TypeTransferSubmitted:
		return Todo
	case TypePendingSign, TypeTransferSigned:
		return Sign
	default:
		return Result
	}
}

// PendingCategories 计入「待处理」角标的分类（todo + sign，不含 result）。
// 每次返回新切片，避免调用方修改共享状态。
func PendingCategories() []string {
	return []string{Todo, Sign}
}
