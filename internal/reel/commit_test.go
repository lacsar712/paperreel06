package reel

import (
	"errors"
	"strings"
	"testing"
)

// 越界交接条：ID/Body 非法（空），校验本应拦截，不能落入纸卷批次表（MemStore.log）。
func TestApplyValidated_RejectsInvalid_ReachesNoBatch(t *testing.T) {
	var v BodyValidator
	s := &MemStore{}

	cases := []struct {
		name string
		it   Item
	}{
		{"空ID越界", Item{ID: "", Body: "Reel=TG01-12 epoch=4"}},
		{"空Body越界", Item{ID: "TG01-12", Body: ""}},
		{"全空非法", Item{ID: "", Body: ""}},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			before := len(s.log)
			err := ApplyValidated(v, s, c.it)
			if err == nil {
				t.Fatalf("ApplyValidated: 非法交接条 %q 未被校验拦截，仍提交", c.it)
			}
			after := len(s.log)
			if after != before {
				t.Fatalf("纸卷批次表被污染：越界条写入 store，log %d -> %d", before, after)
			}
		})
	}
}

// 合法交接条：校验通过，正常提交到纸卷批次表，Last() 记到最新卷 ID。
func TestApplyValidated_AcceptsValid_CommitsToBatch(t *testing.T) {
	var v BodyValidator
	s := &MemStore{}

	it := Item{ID: "TG01-12-中班", Body: "Reel=TG01-12 level=0.5 epoch=4"}
	if err := ApplyValidated(v, s, it); err != nil {
		t.Fatalf("合法交接条被误拒: %v", err)
	}
	if got := s.Last(); got != it.ID {
		t.Fatalf("Last() = %q, want %q（批次表未记到最新卷 ID）", got, it.ID)
	}
	if len(s.log) != 1 || s.log[0] != it {
		t.Fatalf("批次表内容不符: %#v", s.log)
	}
}

// 校验失败的错误必须带可识别前缀，便于交接班 22·中班 追责定位。
func TestApplyValidated_ErrorWrapsValidation(t *testing.T) {
	var v BodyValidator
	s := &MemStore{}

	err := ApplyValidated(v, s, Item{ID: "", Body: ""})
	if err == nil {
		t.Fatal("expected error for invalid item")
	}
	if !strings.HasPrefix(err.Error(), "apply-validated:") {
		t.Fatalf("错误缺少链路前缀: %v", err)
	}
	if !errors.Is(err, errEmptyBody) && !strings.Contains(err.Error(), "empty Reel") {
		t.Fatalf("错误未携带校验原因: %v", err)
	}
}

// errEmptyBody 仅用于断言便利；真实错误由 BodyValidator 产出。
var errEmptyBody = errors.New("empty Reel body")
