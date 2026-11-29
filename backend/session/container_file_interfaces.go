//go:build !ssh_only
// +build !ssh_only

package session

import (
	"context"
	"io"
)

// ContainerFileBackend 是容器文件会话的最小命令通道（由 container 包的
// FileBackend 适配器实现；容器包已依赖 session 包，故在 session 侧定义接口）。
type ContainerFileBackend interface {
	// ExecRun 在容器内以 sh -c 执行脚本，返回 stdout；stderr 并入错误。
	ExecRun(ctx context.Context, script string) ([]byte, error)
	// ExecStdin 带全量标准输入执行（小内容写入用）。
	ExecStdin(ctx context.Context, script string, stdin []byte) ([]byte, error)
	// ExecStdinStream 流式标准输入（本机 tar 流直达容器，大文件不落内存）。
	ExecStdinStream(ctx context.Context, script string, stdin io.Reader) ([]byte, error)
	// CpRaw 打开容器路径的 tar 导出流（docker cp <cid>:<path> -）。
	CpRaw(ctx context.Context, containerPath string) (RawStream, error)
	// CpToFile 把容器路径复制到宿主机文件（nerdctl 等不支持 stdout 导出时的中转）。
	CpToFile(ctx context.Context, cid, remotePath, destPath string) error
	// HostRun 在宿主机执行命令（中转文件的 cat/rm 清理）。
	HostRun(ctx context.Context, argv []string) ([]byte, error)
	// HostRaw 打开宿主机命令的 stdout 二进制流。
	HostRaw(ctx context.Context, argv []string) (RawStream, error)
}

// RawStream 是二进制子流：读毕 EOF 后 Wait 回收，提前中止用 Close。
type RawStream interface {
	io.ReadCloser
	Wait() error
}
