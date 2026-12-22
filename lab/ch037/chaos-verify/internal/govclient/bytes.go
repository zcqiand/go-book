// 写作期引入的教学片段，非冻结 tag v0.2.6-20261210 存量。
package govclient

import "bytes"

func bytesReader(b []byte) *bytes.Reader { return bytes.NewReader(b) }
