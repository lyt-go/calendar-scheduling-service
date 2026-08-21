package nilsyncservice

import (
	"errors"

	"calendar/internal/calendarbuilder"
	"calendar/internal/providerloader"
)

// Sync 用 runtime 中的 provider 对指定日历做一次同步，并将数量写入状态。
// 当 runtime 未就绪（provider 不可用或状态未初始化）时返回错误，
// 而不是在调用 typed-nil provider 时 panic 再被吞成成功。
func Sync(runtime *calendarbuilder.Runtime, calendarID string) (count int, err error) {
	if runtime == nil {
		return 0, errors.New("sync runtime is not initialized")
	}
	if !providerloader.Usable(runtime.Provider) {
		return 0, errors.New("calendar provider is not usable")
	}
	if runtime.State == nil || !runtime.State.Ready() {
		return 0, errors.New("sync state is not initialized")
	}
	count = runtime.Provider.Count(calendarID)
	runtime.State.Put(calendarID, count)
	return count, nil
}
