//go:build android && !cgo

package client

// android + !cgo 是不受支持的构建配置: 这里故意引用一个未定义的标识符, 让编译期就失败。
//
// Android 没有 /etc/resolv.conf, 域名解析由 netd 提供 (bionic 的 getaddrinfo)。
// 关掉 cgo 后 Go 只剩纯 Go 解析器, 读不到 resolv.conf 就回退到 127.0.0.1:53 / [::1]:53
// (net/dnsconfig.go 的 defaultNS; net/conf.go 的注释原话: "DNS requests don't work on
// Android, so prefer the cgo resolver")。这样的客户端进程能起、却解析不了任何域名,
// 永远停在 "control recovering from failure dial tcp: lookup <host> on [::1]:53"。
// ⇒ android 必须用 NDK 工具链开 cgo 编译 (见 Makefile 的 BUILD_ANDROID_CLIENT)。
// 宁可在这里编译失败, 也不要发布一个连不上服务器的客户端。
var _ = androidClientMustBeBuiltWithCgoAndTheAndroidNDK
