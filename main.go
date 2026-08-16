package main

import (
	"flag"
	"fmt"

	"github.com/kkye69/metricbase/internal/api"
	"github.com/kkye69/metricbase/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	cap := flag.Int("cap", 0, "每条序列最大点数，0 表示不限")
	flag.Parse()

	db := store.New(*cap)
	srv := api.New(db)
	fmt.Printf("metricbase 监听 %s\n", *addr)
	fmt.Println("写点:  POST /write  {\"name\":\"cpu\",\"value\":0.5,\"ts\":0}")
	fmt.Println("查询:  GET  /query?name=cpu&agg=avg&start=-1h")
	if err := srv.Listen(*addr); err != nil {
		fmt.Fprintf(flag.CommandLine.Output(), "服务挂了: %v\n", err)
	}
}
