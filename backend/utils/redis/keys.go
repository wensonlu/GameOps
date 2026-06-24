package redisutil

import "fmt"

func WelfareTaskLockKey(taskID uint64) string {
	return fmt.Sprintf("gameops:welfare:task:%d:lock", taskID)
}

func WelfareTaskProgressKey(taskID uint64) string {
	return fmt.Sprintf("gameops:welfare:task:%d:progress", taskID)
}

func WelfareTaskDoneUIDKey(taskID uint64) string {
	return fmt.Sprintf("gameops:welfare:task:%d:done_uids", taskID)
}

func WelfareTaskFailUIDKey(taskID uint64) string {
	return fmt.Sprintf("gameops:welfare:task:%d:fail_uids", taskID)
}
