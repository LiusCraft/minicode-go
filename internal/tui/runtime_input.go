package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m *model) handleKey(msg tea.KeyPressMsg) (bool, tea.Cmd) {
	if m.pendingPermission != nil {
		switch msg.String() {
		case "y", "enter":
			m.resolvePermission(nil)
			return true, waitExternalCmd(m.externalEvents)
		case "n", "esc":
			m.resolvePermission(fmt.Errorf("permission denied"))
			return true, waitExternalCmd(m.externalEvents)
		case "ctrl+c":
			m.resolvePermission(fmt.Errorf("permission denied"))
			m.stop()
			return true, tea.Quit
		default:
			return true, nil
		}
	}

	switch msg.String() {
	case "ctrl+c":
		m.stop()
		return true, tea.Quit
	case "ctrl+o":
		m.showHistory = !m.showHistory
		return true, nil
	case "ctrl+t":
		m.showLatestDetails = !m.showLatestDetails
		return true, nil

	case "esc":
		if m.focusAgent != "" {
			m.focusAgent = ""
			if m.taskTree != nil {
				m.taskTree.SelectRoot()
			}
			m.statusText = "Ready"
			return true, nil
		}
		if m.running && m.runCancel != nil {
			m.runCancel()
			m.statusText = "Interrupt requested"
			return true, nil
		}
		return true, nil

	case "pgup":
		m.viewport.PageUp()
		return true, nil
	case "pgdown":
		m.viewport.PageDown()
		return true, nil

	case "up":
		if m.focusAgent != "" {
			m.viewport.ScrollUp(1)
			return true, nil
		}
		if m.taskTree != nil && m.taskTree.Len() > 0 {
			if m.taskTree.IsRootSelected() {
				// 已在最顶，不做操作
			} else if m.taskTree.SelectedIdx() == 0 {
				m.taskTree.SelectRoot()
			} else {
				m.taskTree.Select(m.taskTree.SelectedIdx() - 1)
			}
			return true, nil
		}
		m.viewport.ScrollUp(1)
		return true, nil

	case "down":
		if m.focusAgent != "" {
			m.viewport.ScrollDown(1)
			return true, nil
		}
		if m.taskTree != nil && m.taskTree.Len() > 0 {
			if m.taskTree.IsRootSelected() {
				m.taskTree.Select(0)
			} else {
				idx := m.taskTree.SelectedIdx()
				if idx < m.taskTree.Len()-1 {
					m.taskTree.Select(idx + 1)
				}
			}
			return true, nil
		}
		m.viewport.ScrollDown(1)
		return true, nil

	case "home":
		m.viewport.GotoTop()
		return true, nil
	case "end":
		m.viewport.GotoBottom()
		return true, nil
	case "ctrl+l":
		m.resetInputBox()
		return true, nil
	case "ctrl+j", "shift+enter", "alt+enter":
		m.inputBox.InsertString("\n")
		return true, nil

	case "enter":
		// 输入框有内容时优先发送消息，不处理树导航
		prompt := strings.TrimSpace(m.inputBox.Value())
		if prompt == "" && m.focusAgent == "" && m.taskTree != nil && (m.taskTree.Len() > 0 || m.taskTree.IsRootSelected()) {
			node := m.taskTree.SelectedNode()
			if node != nil {
				if node.ID == "main" {
					m.focusAgent = ""
					m.statusText = "Main session"
				} else if m.subagentMgr != nil {
					m.focusAgent = node.ID
					m.statusText = fmt.Sprintf("Viewing subagent %s", m.focusAgent)
				}
				return true, nil
			}
		}
		// 处理 / 开头的命令
		if strings.HasPrefix(prompt, "/") {
			if prompt == "/status" {
				m.resetInputBox()
				m.showStatus()
				return true, nil
			}
			m.statusText = fmt.Sprintf("Unknown command: %s", prompt)
			return true, nil
		}
		if m.running {
			m.statusText = "Agent is already running"
			return true, nil
		}
		if prompt == "" {
			return true, nil
		}
		m.resetInputBox()
		m.startRun(prompt)
		return true, nil

	case "x":
		if m.focusAgent != "" && m.subagentMgr != nil {
			m.subagentMgr.Kill(m.focusAgent)
			if m.taskTree != nil {
				m.taskTree.RemoveChild(m.focusAgent)
				m.taskTree.SelectRoot()
			}
			m.focusAgent = ""
			m.statusText = "Subagent killed"
			return true, nil
		}
		if m.taskTree != nil && !m.taskTree.IsRootSelected() {
			node := m.taskTree.SelectedNode()
			if node != nil && node.ID != "main" && m.subagentMgr != nil {
				m.subagentMgr.Kill(node.ID)
				m.taskTree.RemoveChild(node.ID)
				m.statusText = "Subagent killed"
				return true, nil
			}
		}
		return false, nil
	}

	return false, nil
}

func (m *model) resetInputBox() {
	m.inputBox.Reset()
	m.updateInputBoxLayout(max(10, m.viewport.Width()+2))
	m.inputBox.Focus()
}

func (m *model) updateInputBoxLayout(innerWidth int) {
	contentWidth := max(8, innerWidth-2)
	m.inputBox.SetWidth(contentWidth)

	lineCount := measureInputHeight(m.inputBox.Value(), contentWidth)
	maxHeight := max(1, min(10, max(1, m.height/3)))
	if lineCount > maxHeight {
		lineCount = maxHeight
	}
	m.inputBox.SetHeight(lineCount)
}
