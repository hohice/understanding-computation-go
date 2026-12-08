package ch08

import (
	"testing"
	"time"
)

// 对角线悖论：oracle 说"会停机"，对角线程序就死循环。
func TestDiagonalContradiction_OracleSaysHalts(t *testing.T) {
	oracleSaid, actuallyHalted := Demonstrate(true)
	if !oracleSaid || actuallyHalted {
		t.Errorf("oracle 说会停机（%v），但实际停机 = %v —— 应相反", oracleSaid, actuallyHalted)
	}
}

// oracle 说"不会停机"，对角线程序就立即停机。
func TestDiagonalContradiction_OracleSaysNever(t *testing.T) {
	oracleSaid, actuallyHalted := Demonstrate(false)
	if oracleSaid || !actuallyHalted {
		t.Errorf("oracle 说不停机（%v），但实际停机 = %v —— 应相反", oracleSaid, actuallyHalted)
	}
}

// GroundTruth 自身的健全性检查：平凡程序能观测到停机；死循环程序观测为不停机。
// 注意：不要用"运行并观测"作为 oracle 去判定对角线程序 ——
// 对角线程序会调用 oracle 判定自己，导致无限嵌套模拟。
// 这正是停机问题不可判定的一个直观侧面：模拟法对自指程序失效。
func TestGroundTruthSanity(t *testing.T) {
	r := &registry{programs: map[string]Program{}}
	r.programs["trivial"] = func(string) {}
	r.programs["loop"] = func(string) {
		for {
			time.Sleep(time.Millisecond)
		}
	}
	if !r.GroundTruth("trivial", "x", 100*time.Millisecond) {
		t.Error("平凡程序应观测为停机")
	}
	if r.GroundTruth("loop", "x", 100*time.Millisecond) {
		t.Error("死循环程序应观测为（超时）不停机")
	}
}
