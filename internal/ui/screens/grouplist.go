package screens

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rezayaghobi-dev/sshelf/internal/model"
	"github.com/rezayaghobi-dev/sshelf/internal/ui/keys"
	"github.com/rezayaghobi-dev/sshelf/internal/ui/styles"
)

type GroupSelectedMsg struct {
	Index int
}

type GroupList struct {
	groups []model.Group
	cursor int
	width  int
	height int
}

func NewGroupList(groups []model.Group) GroupList {
	return GroupList{groups: groups, cursor: 0}
}

func (g GroupList) Cursor() int { return g.cursor }

func (g GroupList) Init() tea.Cmd { return nil }

func (g GroupList) Update(msg tea.Msg) (GroupList, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		g.width = msg.Width
		g.height = msg.Height
	case tea.KeyMsg:
		switch {
		case keys.Match(msg, keys.GroupList.Up):
			if g.cursor > 0 {
				g.cursor--
			}
		case keys.Match(msg, keys.GroupList.Down):
			if g.cursor < len(g.groups)-1 {
				g.cursor++
			}
		case keys.Match(msg, keys.GroupList.Enter):
			if len(g.groups) > 0 {
				return g, func() tea.Msg { return GroupSelectedMsg{Index: g.cursor} }
			}
		case keys.Match(msg, keys.GroupList.Quit):
			return g, tea.Quit
		}
	}
	return g, nil
}

func (g GroupList) View() string {
	totalHosts := 0
	for _, group := range g.groups {
		totalHosts += len(group.Hosts)
	}
	meta := fmt.Sprintf("%d groups · %d hosts", len(g.groups), totalHosts)
	header := styles.RenderBanner("Fast SSH connection manager", meta)

	var rows string
	if len(g.groups) == 0 {
		welcome := "\n"
		welcome += styles.GroupName.Render("  Welcome to SSHELF!") + "\n\n"
		welcome += styles.ListItemDim.Render("  You have no server groups yet.") + "\n"
		welcome += styles.ListItemDim.Render("  Press ") + styles.HelpKey.Render(" a ") + styles.ListItemDim.Render(" to create your first group,") + "\n"
		welcome += styles.ListItemDim.Render("  then add hosts to it and connect with ") + styles.HelpKey.Render(" enter ") + styles.ListItemDim.Render(".") + "\n\n"
		welcome += styles.ListItemDim.Render("  Config: ~/.config/sshelf/config.toml") + "\n"
		rows = welcome
	}

	for i, group := range g.groups {
		cursor := "  "
		if i == g.cursor {
			cursor = styles.FocusIndicator.Render("▸ ")
		}

		accent := styles.Accent(group.Color)
		name := styles.GroupName.Render(group.Name)
		count := styles.GroupCount.Render(fmt.Sprintf("%d hosts", len(group.Hosts)))

		line := fmt.Sprintf("%s%s %s  %s", cursor, accent, name, count)

		if group.Description != "" {
			line += styles.ListItemDim.Render(" — " + group.Description)
		}

		rows += line + "\n"
	}

	content := styles.ContentBox.Render(rows)

	help := styles.RenderHelp(
		"↑↓", "move", "↵", "open",
		"a", "add", "e", "edit", "d", "delete",
		"/", "search", "s", "sync", "q", "quit",
	)

	return header + "\n" + content + "\n" + help + "\n"
}
