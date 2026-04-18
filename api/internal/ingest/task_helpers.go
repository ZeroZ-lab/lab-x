package ingest

import "fmt"

func buildUploadCompletionWarning(writtenAtoms, skippedAtoms int) string {
	if skippedAtoms <= 0 {
		return ""
	}
	return fmt.Sprintf("部分完成：%d 个原子已写入，%d 个原子因低置信度或处理失败被跳过", writtenAtoms, skippedAtoms)
}
