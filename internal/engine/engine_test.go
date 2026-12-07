package engine_test

import (
	"testing"

	"classifier/internal/chain"
	"classifier/internal/engine"
	"classifier/internal/model"
	"classifier/internal/tariff"
	"classifier/internal/verify"
)

func newEngine() *engine.Engine {
	sch := tariff.Default()
	return engine.New(model.Default(), verify.New(sch), sch)
}

func TestBacktrackOnRejectedStep(t *testing.T) {
	eng := newEngine()
	cs := eng.Classify(chain.Commodity{
		Name: "棉制针织男衬衫", Material: "棉", Use: "衬衫", Processing: "针织",
	})
	if len(cs.Attempts) != 2 {
		t.Fatalf("第一条路被章注驳回后应换路再推,共2次尝试,实际%d次", len(cs.Attempts))
	}
	if cs.Attempts[0].Result.OK {
		t.Fatal("第一条理由链应被章注62-1驳回")
	}
	if cs.FinalCode != "6105.20" || cs.Status != engine.StatusPending {
		t.Fatalf("应换路定到6105.20待确认,实际%s[%s]", cs.FinalCode, cs.Status)
	}
	if len(cs.Rejected) != 1 {
		t.Fatalf("应记录1条被驳回的路径,实际%d条", len(cs.Rejected))
	}
}

func TestEssentialCharacterBacktrack(t *testing.T) {
	eng := newEngine()
	cs := eng.Classify(chain.Commodity{
		Name: "瓷制茶具套装", Material: "瓷", Use: "茶具", Processing: "烧制",
		IsSet: true, Essential: "茶壶",
	})
	if cs.FinalCode != "6911.10" || cs.Status != engine.StatusPending {
		t.Fatalf("成套货应按基本特征(茶壶)定到6911.10,实际%s[%s]", cs.FinalCode, cs.Status)
	}
}

func TestLaterCodeBacktrack(t *testing.T) {
	eng := newEngine()
	cs := eng.Classify(chain.Commodity{
		Name: "棉涤混纺针织套头衫", Material: "棉涤各半", Use: "套头衫", Processing: "针织",
	})
	if cs.FinalCode != "6110.30" {
		t.Fatalf("两号均说得通应取靠后的6110.30,实际%s", cs.FinalCode)
	}
}

func TestPracticeFallback(t *testing.T) {
	eng := newEngine()
	// 回话清单里没有这种商品,模型无路可走,按常见做法来。
	cs := eng.Classify(chain.Commodity{
		Name: "粗陶旅行茶具", Material: "陶", Use: "茶具", Processing: "烧制",
	})
	if cs.Status != engine.StatusPractice || cs.FinalCode != "6912.00" {
		t.Fatalf("拿不准应按常见做法暂归6912.00,实际%s[%s]", cs.FinalCode, cs.Status)
	}
}

func TestManualWhenNoPractice(t *testing.T) {
	eng := newEngine()
	cs := eng.Classify(chain.Commodity{
		Name: "发光树脂摆件", Material: "树脂", Use: "摆件", Processing: "注塑",
	})
	if cs.Status != engine.StatusManual {
		t.Fatalf("无常见做法可循应转人工,实际[%s]", cs.Status)
	}
}

func TestHumanApproveAndReject(t *testing.T) {
	eng := newEngine()
	cs := eng.Classify(chain.Commodity{
		Name: "棉制针织男衬衫", Material: "棉", Use: "衬衫", Processing: "针织",
	})
	// 归类员不点头:驳回后换路重推,模型无路可走则按常见做法。
	if _, err := eng.Reject(cs.ID); err != nil {
		t.Fatalf("驳回失败: %v", err)
	}
	cs, _ = eng.Get(cs.ID)
	if cs.Status != engine.StatusPractice {
		t.Fatalf("驳回重推后应按常见做法待定,实际[%s]", cs.Status)
	}
	// 再点头,定案。
	if _, err := eng.Approve(cs.ID); err != nil {
		t.Fatalf("确认失败: %v", err)
	}
	cs, _ = eng.Get(cs.ID)
	if cs.Status != engine.StatusApproved {
		t.Fatalf("点头后应定案,实际[%s]", cs.Status)
	}
	// 定案后不能再驳回。
	if _, err := eng.Reject(cs.ID); err == nil {
		t.Fatal("定案后不应再允许驳回")
	}
}
