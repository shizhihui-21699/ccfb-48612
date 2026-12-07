package verify_test

import (
	"strings"
	"testing"

	"classifier/internal/chain"
	"classifier/internal/tariff"
	"classifier/internal/verify"
)

var vf = verify.New(tariff.Default())

var knittedShirt = chain.Commodity{
	Name: "棉制针织男衬衫", Material: "棉", Use: "衬衫", Processing: "针织",
}

func TestChapterNoteExclusion(t *testing.T) {
	// 针织衬衫落到第62章,章注62-1写明排除,直接出局。
	ch := chain.Chain{
		ID: "bad",
		Steps: []chain.Step{
			{Rule: chain.RuleHeadingMatch, Citation: "品目62.05", Candidates: []string{"6205.20"}, Chosen: "6205.20"},
		},
		FinalCode: "6205.20",
	}
	res := vf.Verify(knittedShirt, ch)
	if res.OK {
		t.Fatal("应被章注驳回却通过了")
	}
	if res.FailedAt != 0 {
		t.Fatalf("应在第1步出局,实际第%d步", res.FailedAt+1)
	}
	if !strings.Contains(res.Verdicts[0].Reason, "直接出局") {
		t.Fatalf("驳回理由应说明直接出局,实际: %s", res.Verdicts[0].Reason)
	}
}

func TestSpecificOverGeneral(t *testing.T) {
	// 男衬衫(6105)比T恤汗衫(6109)列名更具体,选6109应被驳回。
	ch := chain.Chain{
		ID: "general",
		Steps: []chain.Step{
			{Rule: chain.RuleSpecific, Citation: "归类总规则三(一)", Candidates: []string{"6105", "6109"}, Chosen: "6109"},
			{Rule: chain.RuleHeadingMatch, Citation: "子目6109.10", Candidates: []string{"6109.10"}, Chosen: "6109.10"},
		},
		FinalCode: "6109.10",
	}
	res := vf.Verify(knittedShirt, ch)
	if res.OK || res.FailedAt != 0 {
		t.Fatalf("一般列名压过具体列名应在第1步被驳回: %+v", res)
	}
}

func TestEssentialCharacter(t *testing.T) {
	teaSet := chain.Commodity{
		Name: "瓷制茶具套装", Material: "瓷", Use: "茶具", Processing: "烧制",
		IsSet: true, Essential: "茶壶",
	}
	wrong := chain.Chain{
		ID: "wrong-part",
		Steps: []chain.Step{
			{Rule: chain.RuleEssential, Citation: "归类总规则三(二)", Candidates: []string{"6912.00"}, Chosen: "茶杯"},
		},
		FinalCode: "6912.00",
	}
	if res := vf.Verify(teaSet, wrong); res.OK {
		t.Fatal("基本特征选错部件却通过了")
	}

	// 非成套货不适用基本特征规则。
	notSet := chain.Commodity{Name: "瓷茶壶", Material: "瓷", Use: "茶具"}
	if res := vf.Verify(notSet, wrong); res.OK {
		t.Fatal("非成套货引用基本特征规则却通过了")
	}
}

func TestLaterCode(t *testing.T) {
	pullover := chain.Commodity{
		Name: "棉涤混纺针织套头衫", Material: "棉涤各半", Use: "套头衫", Processing: "针织",
	}
	mk := func(chosen string) chain.Chain {
		return chain.Chain{
			ID: "tie-" + chosen,
			Steps: []chain.Step{
				{Rule: chain.RuleLaterCode, Citation: "归类总规则三(三)", Candidates: []string{"6110.20", "6110.30"}, Chosen: chosen},
			},
			FinalCode: chosen,
		}
	}
	if res := vf.Verify(pullover, mk("6110.20")); res.OK {
		t.Fatal("都说得通时取靠前的税号却通过了")
	}
	if res := vf.Verify(pullover, mk("6110.30")); !res.OK {
		t.Fatalf("取靠后税号应通过: %+v", res.Verdicts)
	}
}

func TestFullChainPasses(t *testing.T) {
	// 一条合规的完整理由链:章注定位 -> 具体列名 -> 列名核对。
	ch := chain.Chain{
		ID: "good",
		Steps: []chain.Step{
			{Rule: chain.RuleChapterNote, Citation: "章注62-1", Candidates: []string{"6105", "6109"}, Chosen: "6105"},
			{Rule: chain.RuleSpecific, Citation: "归类总规则三(一)", Candidates: []string{"6105", "6109"}, Chosen: "6105"},
			{Rule: chain.RuleHeadingMatch, Citation: "子目6105.20", Candidates: []string{"6105.20", "6105.90"}, Chosen: "6105.20"},
		},
		FinalCode: "6105.20",
	}
	res := vf.Verify(knittedShirt, ch)
	if !res.OK {
		t.Fatalf("合规理由链应全部通过: %+v", res.Verdicts)
	}
	if len(res.Verdicts) != 3 {
		t.Fatalf("应有3步结论,实际%d步", len(res.Verdicts))
	}
}

func TestMissingCitation(t *testing.T) {
	ch := chain.Chain{
		ID: "ghost",
		Steps: []chain.Step{
			{Rule: chain.RuleChapterNote, Citation: "章注99-9", Candidates: []string{"6105"}, Chosen: "6105"},
		},
		FinalCode: "6105",
	}
	if res := vf.Verify(knittedShirt, ch); res.OK {
		t.Fatal("引用不存在的章注却通过了")
	}
}
