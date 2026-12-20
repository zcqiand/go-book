// ch033 wslisten —— 端到端实测订阅探针：拨演进态服务 /api/ws，逐帧逐字落文件。
//
// 演进里程碑·非冻结 tag 存量·写作期引入（2026-12-18，ch033 B1 臂）。
// 用法: go run ./cmd/wslisten -url ws://127.0.0.1:5211/api/ws -token <JWT> -secs 20 -out frames.log
// 输出格式（每行）: unixnano_recv<TAB>frame_json；握手结果/错误也逐字入文件。
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	url := flag.String("url", "", "ws url")
	token := flag.String("token", "", "bearer jwt")
	secs := flag.Int("secs", 15, "listen duration seconds")
	out := flag.String("out", "", "output file (default stdout)")
	flag.Parse()

	var w *os.File
	if *out == "" {
		w = os.Stdout
	} else {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "create:", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}
	fail := func(format string, a ...any) {
		fmt.Fprintf(w, "ERROR\t"+format+"\n", a...)
		fmt.Fprintf(os.Stderr, "listen failed: "+format+"\n", a...)
		os.Exit(1)
	}

	hdr := map[string][]string{"Authorization": {"Bearer " + *token}}
	t0 := time.Now().UnixNano()
	conn, resp, err := websocket.DefaultDialer.Dial(*url, hdr)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		fail("handshake failed status=%d err=%v", status, err)
		return
	}
	defer conn.Close()
	fmt.Fprintf(w, "HANDSHAKE_OK\tstatus=%d\tlatency_ns=%d\n", resp.StatusCode, time.Now().UnixNano()-t0)

	deadline := time.Now().Add(time.Duration(*secs) * time.Second)
	conn.SetReadDeadline(deadline)
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Fprintf(w, "READ_END\t%v\n", err)
			return
		}
		fmt.Fprintf(w, "%d\t%s\n", time.Now().UnixNano(), string(msg))
	}
}
