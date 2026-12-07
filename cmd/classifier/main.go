// 归类核验服务:录入商品的材质、用途、加工程度,
// 模型(眼下由回话清单扮演)给出理由链,服务逐步核验,归类员点头定案。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"classifier/internal/api"
	"classifier/internal/chain"
	"classifier/internal/engine"
	"classifier/internal/model"
	"classifier/internal/tariff"
	"classifier/internal/verify"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	demo := flag.Bool("demo", false, "跑一遍内置示例后退出,不启动服务")
	flag.Parse()

	sch := tariff.Default()
	eng := engine.New(model.Default(), verify.New(sch), sch)

	if *demo {
		runDemo(eng)
		return
	}

	log.Printf("归类核验服务监听 %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, api.New(eng).Handler()))
}

// runDemo 用几件典型商品把"提议-核验-驳回回溯-点头"流程走一遍。
func runDemo(eng *engine.Engine) {
	goods := []chain.Commodity{
		{Name: "棉制针织男衬衫", Material: "棉", Use: "衬衫", Processing: "针织"},
		{Name: "瓷制茶具套装", Material: "瓷", Use: "茶具", Processing: "烧制", IsSet: true, Essential: "茶壶"},
		{Name: "棉涤混纺针织套头衫", Material: "棉涤各半", Use: "套头衫", Processing: "针织"},
		{Name: "粗陶旅行茶具", Material: "陶", Use: "茶具", Processing: "烧制"},
	}
	var first *engine.Case
	for _, g := range goods {
		cs := eng.Classify(g)
		if first == nil {
			first = cs
		}
		fmt.Printf("=== %s [%s] ===\n", g.Name, cs.ID)
		for _, a := range cs.Attempts {
			fmt.Printf("  理由链 %s -> %s\n", a.Chain.ID, a.Chain.FinalCode)
			for _, vd := range a.Result.Verdicts {
				mark := "✓"
				if !vd.OK {
					mark = "✗"
				}
				fmt.Printf("    %s 第%d步(%s): %s\n", mark, vd.Step+1, vd.Rule, vd.Reason)
			}
		}
		fmt.Printf("  结论: %s 状态: %s (%s)\n\n", cs.FinalCode, cs.Status, cs.Note)
	}

	// 归类员点头,定案。
	if _, err := eng.Approve(first.ID); err == nil {
		fmt.Printf("=== 归类员确认 %s: %s 定案为 %s ===\n", first.ID, first.Commodity.Name, first.FinalCode)
	}
}
