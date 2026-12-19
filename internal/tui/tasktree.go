package tui

import (
	"fmt"
	"strings"
	"time"
)

// ── 状态 ──────────────────────────────────────────────────────────────

type taskStatus int

const (
	taskPending   taskStatus = iota
	taskRunning
	taskCompleted
	taskFailed
	taskKilled
)

// ── 节点 ──────────────────────────────────────────────────────────────

type taskNode struct {
	ID        string
	Label     string
	AgentType string
	Status    taskStatus
	StepCount int
	StartedAt time.Time
	Children  []*taskNode
	parent    *taskNode
}

// ── 树 ────────────────────────────────────────────────────────────────
//
// selected: -1 = 选中 root（"main"），0..Len-1 = 选中对应子节点

type taskTree struct {
	root     *taskNode
	nodes    map[string]*taskNode
	selected int
}

func newTaskTree() *taskTree {
	return &taskTree{
		root: &taskNode{
			ID:     "main",
			Label:  "main",
			Status: taskPending,
		},
		nodes:    make(map[string]*taskNode),
		selected: -1, // 默认选中 root
	}
}

func (t *taskTree) UpsertChild(id, label, agentType string) *taskNode {
	if n, ok := t.nodes[id]; ok {
		if label != "" {
			n.Label = label
		}
		return n
	}
	n := &taskNode{
		ID:        id,
		Label:     label,
		AgentType: agentType,
		Status:    taskPending,
		StartedAt: time.Now(),
	}
	t.nodes[id] = n
	n.parent = t.root
	t.root.Children = append(t.root.Children, n)
	return n
}

func (t *taskTree) SetStatus(id string, s taskStatus) {
	if n, ok := t.nodes[id]; ok {
		n.Status = s
	}
}

func (t *taskTree) SetSteps(id string, n int) {
	if node, ok := t.nodes[id]; ok {
		node.StepCount = n
	}
}

func (t *taskTree) Len() int { return len(t.root.Children) }

func (t *taskTree) Children() []*taskNode { return t.root.Children }

// Select 选中子节点 i（0..N-1），越界则钳位
func (t *taskTree) Select(i int) {
	if len(t.root.Children) == 0 {
		t.selected = -1
		return
	}
	if i < 0 {
		i = 0
	}
	if i >= len(t.root.Children) {
		i = len(t.root.Children) - 1
	}
	t.selected = i
}

// SelectRoot 选中根节点（main）
func (t *taskTree) SelectRoot() { t.selected = -1 }

// IsRootSelected 当前是否选中根节点
func (t *taskTree) IsRootSelected() bool { return t.selected == -1 }

// RemoveChild 删除子节点并调整选中索引
func (t *taskTree) RemoveChild(id string) {
	idx := -1
	for i, child := range t.root.Children {
		if child.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return
	}
	t.root.Children = append(t.root.Children[:idx], t.root.Children[idx+1:]...)
	delete(t.nodes, id)

	// 调整选中索引
	if len(t.root.Children) == 0 {
		t.selected = -1
	} else if t.selected == idx {
		// 删掉的恰好是选中的，选下一个（或前一个）
		if idx < len(t.root.Children) {
			t.selected = idx
		} else {
			t.selected = len(t.root.Children) - 1
		}
	} else if t.selected > idx {
		t.selected--
	}
}

// SelectedIdx 选中索引（-1 = root）
func (t *taskTree) SelectedIdx() int { return t.selected }

// SelectedNode 返回选中节点（root 或子节点）
func (t *taskTree) SelectedNode() *taskNode {
	if t.selected == -1 {
		return t.root
	}
	if t.selected >= 0 && t.selected < len(t.root.Children) {
		return t.root.Children[t.selected]
	}
	return t.root
}

// Elapsed 返回节点耗时（仅 running 时按当前时间计算）
func (t *taskTree) Elapsed(id string) time.Duration {
	if n, ok := t.nodes[id]; ok {
		if n.Status == taskRunning {
			return time.Since(n.StartedAt)
		}
	}
	return 0
}

// StatusCounts 返回各状态子节点的数量
func (t *taskTree) StatusCounts() map[taskStatus]int {
	counts := make(map[taskStatus]int)
	for _, c := range t.root.Children {
		counts[c.Status]++
	}
	return counts
}

// ── 渲染 ──────────────────────────────────────────────────────────────
//
// 每行格式：指示器(2) + 图标(1) + 间隔(1) + 内容
//   - 指示器：▶ （选中）/ 空格（未选中）
//   - 图标：● （当前 content 展示的 agent）/ ○ （其他）
//   - 内容：标签 + 元信息（子节点有 type/steps/elapsed）

const (
	indicatorSel  = "▶ "  // 选中指示器（固定 2 宽度）
	indicatorNorm = "  "  // 非选中占位（固定 2 宽度）
	iconGap       = " "   // 图标后间隔
)

// Render 渲染整棵树。activeAgentID 表示当前 content 展示的 agent ID
// （"" 表示 main agent）
func (t *taskTree) Render(width int, styles *styles, activeAgentID string) string {
	if len(t.root.Children) == 0 {
		return ""
	}

	var b strings.Builder

	// 根节点
	b.WriteString(t.renderLine(t.root, "main", t.root, activeAgentID == "", t.selected == -1, width, styles))

	// 子节点
	for i, child := range t.root.Children {
		b.WriteByte('\n')
		b.WriteString(t.renderLine(child, child.Label, child, activeAgentID == child.ID, t.selected == i, width, styles))
	}
	return b.String()
}

func (t *taskTree) renderLine(node *taskNode, label string, metaFrom *taskNode, isActive, isSelected bool, width int, styles *styles) string {
	// 前缀：指示器 + 图标
	indicator := indicatorNorm
	indicatorStyle := styles.treeNormal
	if isSelected {
		indicator = indicatorSel
		indicatorStyle = styles.treeSelected
	}

	icon := "○"
	iconStyle := styles.treePending
	if isActive {
		icon = "●"
		iconStyle = styles.treeRunning
	}

	prefix := indicatorStyle.Render(indicator) + iconStyle.Render(icon) + iconGap

	// 标签

	// 元信息（仅子节点有 type/steps/elapsed；root 没有）
	var meta string
	if metaFrom != t.root {
		if metaFrom.AgentType != "" {
			meta = metaFrom.AgentType
		}
		if metaFrom.StepCount > 0 {
			if meta != "" {
				meta += "  "
			}
			meta += fmt.Sprintf("%d步", metaFrom.StepCount)
		}
		if elapsed := t.Elapsed(metaFrom.ID); elapsed > 0 {
			if meta != "" {
				meta += "  "
			}
			meta += fmtDuration(elapsed)
		}
	}

	// 拼合
	metaWidth := 0
	if meta != "" {
		metaWidth = LipglossWidth(meta) + 2
	}
	labelMaxWidth := width - LipglossWidth(prefix) - metaWidth
	if labelMaxWidth < 8 {
		labelMaxWidth = 8
	}
	body := styles.treeLabel.Render(TrimWidth(label, labelMaxWidth))
	if meta != "" {
		body += "  " + styles.treeMeta.Render(meta)
	}

	return trimToWidth(prefix+body, width)
}

// ── 宽度工具 ──────────────────────────────────────────────────────────

// LipglossWidth 估算字符串显示宽度（ASCII=1，中文=2）
func LipglossWidth(s string) int {
	w := 0
	for _, r := range s {
		if r > 0x7f {
			w += 2
		} else {
			w++
		}
	}
	return w
}

// TrimWidth 截断字符串到指定显示宽度，超长加 "..."
func TrimWidth(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	w := 0
	for i, r := range s {
		rw := 1
		if r > 0x7f {
			rw = 2
		}
		if w+rw > maxW {
			return s[:i] + "..."
		}
		w += rw
	}
	return s
}

// ── 时间工具 ──────────────────────────────────────────────────────────

func fmtDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm%02ds", m, s)
}
