package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/harrisonclewis/ship/internal/ops"
	"github.com/harrisonclewis/ship/internal/remote"
)

func (m *model) View() string {
	if m.width <= 0 {
		m.width = 80
	}
	if m.height <= 0 {
		m.height = 24
	}

	var content string
	switch {
	case m.form != nil:
		content = m.viewForm()
	case m.confirm != nil:
		content = m.viewConfirm()
	default:
		switch m.page {
		case pageServers:
			content = m.viewServers()
		case pageActivity:
			content = m.viewActivity()
		case pageServer:
			content = m.viewServer()
		case pageServerActions:
			content = m.viewServerActions()
		case pageAppActions:
			content = m.viewAppActions()
		case pageAppEdit:
			content = m.viewAppEdit()
		case pageOutput:
			content = m.viewOutput()
		case pageRestorePick:
			content = m.viewRestorePick()
		case pageCompare:
			content = m.viewCompare()
		case pageDeployPick:
			content = m.viewDeployPick()
		}
	}

	var sections []string
	sections = append(sections, headerBar(m.crumbs(), m.configPathLabel(), m.dryRun, m.width))
	if m.page == pageServers || m.page == pageActivity {
		sections = append(sections, tabBar(m.tab))
	}
	if m.toast != nil {
		sections = append(sections, renderToast(m.toast, m.width))
	}
	sections = append(sections, content)
	sections = append(sections, renderKeyHints(m.hints(), m.width))

	out := lipgloss.JoinVertical(lipgloss.Left, sections...)
	return styleBase.Width(m.width).Height(m.height).Render(out)
}

func (m *model) crumbs() []string {
	label := ""
	if a := m.outputActivity(); a != nil {
		label = a.label
	}
	switch {
	case m.form != nil:
		f := m.form
		switch f.purpose {
		case formAddServer:
			return []string{"Servers", "New server"}
		case formEditServer:
			name := ""
			if f.server != nil {
				name = f.server.OriginalName
			}
			return []string{"Servers", name, "Edit"}
		case formServerSettings:
			return []string{"Servers", f.serverName, "Settings"}
		case formAddApp:
			return []string{"Servers", f.app.Server, "New app"}
		case formEditApp:
			return []string{"Servers", f.app.Server, f.app.OriginalName, "Edit"}
		case formEditAppSource:
			return []string{"Servers", f.serverName, f.appName, "Source"}
		case formEditAppDomains:
			return []string{"Servers", f.serverName, f.appName, "Domains"}
		case formEditAppCommands:
			return []string{"Servers", f.serverName, f.appName, "Commands"}
		case formDeployVersion:
			return []string{"Servers", f.serverName, f.appName, "Deploy"}
		case formRestorePath:
			return []string{"Servers", f.serverName, f.appName, "Restore"}
		case formLogsService:
			return []string{"Servers", f.serverName, f.appName, "Logs"}
		}
	case m.page == pageServer:
		return []string{"Servers", m.serverName}
	case m.page == pageServerActions:
		return []string{"Servers", m.serverName, "Actions"}
	case m.page == pageAppActions:
		return []string{"Servers", m.serverName, m.appName}
	case m.page == pageAppEdit:
		return []string{"Servers", m.serverName, m.appName, "Edit"}
	case m.page == pageOutput:
		if m.outputBack == pageActivity {
			return []string{"Activity", label}
		}
		return []string{"Servers", m.serverName, label}
	case m.page == pageRestorePick:
		return []string{"Servers", m.serverName, m.appName, "Restore"}
	case m.page == pageCompare:
		return []string{"Servers", m.serverName, m.appName, "Compare"}
	case m.page == pageDeployPick:
		return []string{"Servers", m.serverName, m.appName, "Deploy"}
	case m.page == pageActivity:
		return []string{"Activity"}
	}
	return []string{"Servers"}
}

func (m *model) hints() []keyHint {
	if m.form != nil {
		if m.form.purpose == formEditAppSource {
			if m.sourceFormInDetails() {
				return []keyHint{{"enter", "finish"}, {"tab", "next field"}, {"shift+tab", "previous"}, {"esc", "back to source"}}
			}
			return []keyHint{{"enter", "continue"}, {"↑/↓", "change source"}, {"esc", "back to Edit"}}
		}
		return []keyHint{{"enter", "next/finish"}, {"tab", "next field"}, {"esc", "cancel"}}
	}
	if m.confirm != nil {
		if m.confirm.ack {
			hints := []keyHint{{"enter", "close"}}
			if m.confirm.trustHost != "" {
				hints = append([]keyHint{{"t", "trust " + m.confirm.trustHost}}, hints...)
			}
			return hints
		}
		yes, no := "confirm", "cancel"
		if m.confirm.yesHint != "" {
			yes = m.confirm.yesHint
		}
		if m.confirm.noHint != "" {
			no = m.confirm.noHint
		}
		hints := []keyHint{{"enter/y", yes}, {"esc/n", no}}
		if m.confirm.trustHost != "" {
			hints = append(hints, keyHint{"t", "trust " + m.confirm.trustHost})
		}
		return hints
	}
	switch m.page {
	case pageActivity:
		return []keyHint{{"enter", "output"}, {"tab", "switch"}, {"q", "quit"}}
	case pageServer:
		return []keyHint{
			{"enter", "app"}, {"a", "add app"}, {"m", "actions"}, {"d", "deploy all"},
			{"p", "restart Caddy"}, {"r", "refresh"}, {"esc", "back"}, {"q", "quit"},
		}
	case pageServerActions, pageAppActions, pageAppEdit:
		return []keyHint{{"enter", "run"}, {"esc", "back"}, {"q", "quit"}}
	case pageOutput:
		hints := []keyHint{{"esc", "back"}, {"↑/↓", "scroll"}}
		if a := m.outputActivity(); a != nil && a.state == runRunning {
			hints = append(hints, keyHint{"ctrl+c", "cancel"})
		} else {
			hints = append(hints, keyHint{"q", "quit"})
		}
		return hints
	case pageRestorePick:
		return []keyHint{{"enter", "restore"}, {"p", "local path"}, {"r", "refresh"}, {"esc", "back"}}
	case pageCompare:
		return []keyHint{{"esc", "back"}, {"↑/↓", "scroll"}}
	case pageDeployPick:
		hints := []keyHint{{"enter", "deploy"}, {"tab", "commits/releases"}, {"r", "refresh"}, {"esc", "back"}}
		if m.pickHostKey != nil {
			hints = append([]keyHint{{"t", "trust " + m.pickHostKey.Host}}, hints...)
		}
		return hints
	default:
		return []keyHint{{"enter", "open"}, {"a", "add server"}, {"e", "edit ship.yaml"}, {"r", "refresh"}, {"tab", "switch"}, {"q", "quit"}}
	}
}

func colourFor(kind string) lipgloss.Style {
	switch kind {
	case "success":
		return styleSuccess
	case "warning":
		return styleWarning
	case "error":
		return styleError
	case "accent":
		return styleAccent
	default:
		return styleMuted
	}
}

func (m *model) viewServers() string {
	inner := m.width - 2
	rows := m.visibleServerRows()
	names := m.backend.Servers()
	body := make([]string, 0, rows+1)

	showApps := inner >= 72
	showIP := inner >= 50
	nameW := 18
	ipW := 18
	appsW := 20
	if showApps {
		appsW = min(appsW, inner-2-nameW-ipW-len(requiresAuthentication))
	}
	statusW := inner - 2 - nameW - ipW - appsW
	if !showApps {
		statusW = inner - 2 - nameW - ipW
	}
	if !showIP {
		statusW = inner - 2 - nameW
	}
	if statusW < 12 {
		statusW = 12
	}
	if !showIP {
		nameW = inner - 2 - statusW
		if nameW < 8 {
			nameW = 8
		}
	}
	if showIP && !showApps {
		ipW = inner - 2 - nameW - statusW
		if ipW < 8 {
			ipW = 8
		}
	}

	header := padRight("  NAME", 2+nameW) + styleMuted.Render(padRight("IP", ipW))
	if showApps {
		header += styleMuted.Render(padRight("APPLICATIONS", appsW))
	}
	header += styleMuted.Render(padRight("STATUS", statusW))
	body = append(body, header)

	if len(names) == 0 {
		body = append(body, styleMuted.Render("No servers configured. Press a to add one."))
	} else {
		start := windowStart(m.serverCursor, len(names), rows)
		for i := start; i < len(names) && i < start+rows; i++ {
			name := names[i]
			line := m.serverRow(name, nameW, ipW, appsW, statusW, showIP, showApps, i == m.serverCursor)
			body = append(body, line)
		}
	}
	return panel(fmt.Sprintf("Servers (%d)", len(names)), strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func (m *model) serverRow(name string, nameW, ipW, appsW, statusW int, showIP, showApps, selected bool) string {
	apps := ""
	var appNames []string
	if report, ok := m.statuses[name]; ok {
		for _, st := range report.Apps {
			appNames = append(appNames, st.App)
		}
	} else if state := m.serverConfig(name); state != nil {
		appNames = state.AppNames()
	}
	if len(appNames) > 0 {
		apps = fmt.Sprintf("%d  %s", len(appNames), joinLimited(appNames, appsW-4))
	}
	status, kind := m.statusText(name)
	if status == requiresAuthentication && statusW < len(status) {
		status = "Auth needed"
	}
	ip := m.serverHost(name)

	cursor := " "
	if selected {
		cursor = "›"
	}
	plain := cursor + " " + padRight(clip(name, nameW-1), nameW)
	if showIP {
		plain += padRight(clip(ip, ipW-1), ipW)
	}
	if showApps {
		plain += padRight(clip(apps, appsW-1), appsW)
	}
	total := 2 + nameW + statusW
	if showIP {
		total += ipW
	}
	if showApps {
		total += appsW
	}
	if selected {
		plain += padRight(clip(status, statusW), statusW)
		return styleSelection.Render(fit(plain, total))
	}
	line := styleAccent.Render(cursor+" ") + styleText.Render(padRight(clip(name, nameW-1), nameW))
	if showIP {
		line += styleMuted.Render(padRight(clip(ip, ipW-1), ipW))
	}
	if showApps {
		line += styleMuted.Render(padRight(clip(apps, appsW-1), appsW))
	}
	line += colourFor(kind).Render(clip(status, statusW))
	return line
}

func joinLimited(names []string, width int) string {
	if width <= 0 || len(names) == 0 {
		return ""
	}
	out := ""
	for i, n := range names {
		candidate := n
		if i > 0 {
			candidate = out + ", " + n
		}
		if ansi.StringWidth(candidate) > width {
			if out == "" {
				return clip(n, width)
			}
			return clip(out+", …", width)
		}
		out = candidate
	}
	return out
}

func windowStart(selected, total, visible int) int {
	if total <= visible || visible <= 0 {
		return 0
	}
	start := selected - visible/2
	if start < 0 {
		start = 0
	}
	if start > total-visible {
		start = total - visible
	}
	return start
}

func (m *model) viewActivity() string {
	inner := m.width - 2
	rows := max(1, m.bodyHeight()-4)
	body := []string{}
	showServer := inner >= 70
	showTarget := inner >= 58
	timeW, serverW, actionW, targetW, stateW := 10, 12, 24, 12, 12
	if !showTarget {
		targetW = 0
	}
	if !showServer {
		serverW = 0
	}
	actionW = inner - 2 - timeW - serverW - targetW - stateW
	if actionW < 12 {
		actionW = 12
	}
	header := styleMuted.Render(padRight("TIME", timeW))
	if showServer {
		header += styleMuted.Render(padRight("SERVER", serverW))
	}
	header += styleMuted.Render(padRight("ACTION", actionW))
	if showTarget {
		header += styleMuted.Render(padRight("TARGET", targetW))
	}
	header += styleMuted.Render("STATE")
	body = append(body, header)

	if len(m.activities) == 0 {
		body = append(body, styleMuted.Render("No activity yet. Operations you run appear here."))
	} else {
		start := windowStart(m.activityCur, len(m.activities), rows)
		for i := start; i < len(m.activities) && i < start+rows; i++ {
			a := m.activities[i]
			plain := padRight(a.start.Format("15:04:05"), timeW)
			if showServer {
				plain += padRight(clip(a.req.Server, serverW-1), serverW)
			}
			plain += padRight(clip(a.label, actionW-1), actionW)
			if showTarget {
				plain += padRight(clip(a.req.target(), targetW-1), targetW)
			}
			if i == m.activityCur {
				plain += a.state.String()
				body = append(body, styleSelection.Render(fit(plain, inner)))
				continue
			}
			line := styleMuted.Render(padRight(a.start.Format("15:04:05"), timeW))
			if showServer {
				line += styleText.Render(padRight(clip(a.req.Server, serverW-1), serverW))
			}
			line += styleText.Render(padRight(clip(a.label, actionW-1), actionW))
			if showTarget {
				line += styleMuted.Render(padRight(clip(a.req.target(), targetW-1), targetW))
			}
			line += stateBadge(a.state)
			body = append(body, line)
		}
	}
	return panel(fmt.Sprintf("Activity (%d)", len(m.activities)), strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func (m *model) viewServer() string {
	srv := m.currentServer()
	if srv == nil {
		return panel("Server", styleError.Render("This server is no longer in ship.yaml."), m.width, m.bodyHeight(), false)
	}
	lines := []string{}
	for _, line := range m.syncAlertLines(m.serverName) {
		lines = append(lines, styleWarning.Render("! "+clip(line, m.width-6)))
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	host := srv.Host
	if srv.IsLocal() {
		host = "local"
		if srv.User != "" {
			host += " (" + srv.User + ")"
		}
	}
	hostLine := infoRow("Host", host, 10)
	admin, arch, caddy := "…", "…", "…"
	if state := m.serverConfig(m.serverName); state != nil {
		admin = state.Settings.AdminUser
		arch = state.Arch
		caddy = state.Settings.CaddyImage
	}
	adminLine := infoRow("Admin", admin, 10) + styleMuted.Render(" · ") + styleText.Render(arch)
	caddyLine := infoRow("Caddy", caddy, 10)
	status, kind := m.statusText(m.serverName)
	proxyLine := styleMuted.Render(padRight("Proxy", 10)) + colourFor(kind).Render(status)
	if m.statusLoading[m.serverName] {
		proxyLine += styleMuted.Render("  " + spinner(m.spinnerFrame) + " loading")
	}
	lines = append(lines, hostLine, adminLine, caddyLine, proxyLine)
	if m.varianceLoading[m.serverName] {
		lines = append(lines, styleMuted.Render(spinner(m.spinnerFrame)+" loading configuration…"))
	}
	if errText := m.varianceErr[m.serverName]; errText != "" {
		lines = append(lines, styleError.Render(clip(errText, m.width-6)))
	}
	if report, ok := m.statuses[m.serverName]; ok && report.RebootRequired {
		lines = append(lines, styleWarning.Render("reboot required"))
	} else if err := m.statusErr[m.serverName]; errors.Is(err, remote.ErrSSHAuthentication) {
		lines = append(lines, styleWarning.Render("Press K to unlock your SSH key."))
	} else if err != nil {
		lines = append(lines, styleError.Render(clip(err.Error(), m.width-6)))
	}
	info := strings.Join(lines, "\n")
	infoHeight := strings.Count(info, "\n") + 3
	if infoHeight < 5 {
		infoHeight = 5
	}

	appsHeight := m.bodyHeight() - infoHeight - 1
	if appsHeight < 4 {
		appsHeight = 4
	}
	top := panel("Server", info, m.width, infoHeight, false)
	return lipgloss.JoinVertical(lipgloss.Left, top, "", m.viewApps(appsHeight))
}

func (m *model) viewApps(height int) string {
	inner := m.width - 2
	rows := max(1, height-4)
	entries := m.appEntries()
	body := []string{}

	showDomains := inner >= 76
	showPrevious := inner >= 100
	showType := inner >= 56
	showBadge := inner >= 40
	nameW := 14
	badgeW := 6
	typeW := 8
	currentW := 14
	previousW := 14
	healthW := 10
	configW := 15
	if !showBadge {
		badgeW = 0
	}
	if !showType {
		typeW = 0
	}
	if !showPrevious {
		previousW = 0
	}
	domainsW := 0
	if showDomains {
		domainsW = inner - 2 - nameW - badgeW - typeW - currentW - previousW - configW - healthW
		if domainsW < 6 {
			domainsW = 0
			showDomains = false
		}
	}
	if !showDomains {
		currentW += inner - 2 - nameW - badgeW - typeW - currentW - previousW - configW - healthW
		if currentW < 8 {
			currentW = 8
		}
	}

	header := padRight("  APP", 2+nameW)
	if showBadge {
		header += padRight("", badgeW)
	}
	if showType {
		header += styleMuted.Render(padRight("TYPE", typeW))
	}
	header += styleMuted.Render(padRight("CURRENT", currentW))
	if showPrevious {
		header += styleMuted.Render(padRight("PREVIOUS", previousW))
	}
	header += styleMuted.Render(padRight("CONFIG", configW))
	header += styleMuted.Render(padRight("HEALTH", healthW))
	if showDomains {
		header += styleMuted.Render("DOMAINS")
	}
	body = append(body, header)

	if len(entries) == 0 {
		switch {
		case m.varianceLoading[m.serverName]:
			body = append(body, styleMuted.Render(spinner(m.spinnerFrame)+" loading configuration…"))
		case m.varianceErr[m.serverName] != "":
			body = append(body, styleError.Render(clip(m.varianceErr[m.serverName], inner-2)))
		default:
			body = append(body, styleMuted.Render("No apps configured on this server. Press a to add one."))
		}
	} else {
		start := windowStart(m.appCursor, len(entries), rows)
		loading := m.statusLoading[m.serverName]
		_, haveStatus := m.statuses[m.serverName]
		for i := start; i < len(entries) && i < start+rows; i++ {
			entry := entries[i]
			name := entry.Name
			st, deployed := m.appStatus(m.serverName, name)
			current, previous, health := "", "", ""
			maintenance := false
			badge := ""
			if deployed {
				current = displayAppCurrent(st)
				previous = displayAppValue(st.Previous)
				health = displayAppValue(st.Health)
				maintenance = st.Maintenance
				if st.Newer {
					badge = "NEW"
				}
			} else if loading && !haveStatus {
				current, previous, health = "…", "…", "…"
			} else {
				current, health = "—", "—"
			}
			typ := m.appType(name)
			domains := m.appDomains(name)

			configText := "…"
			if v, ok := m.varianceFor(m.serverName, name); ok {
				configText = v.State
			} else if m.varianceErr[m.serverName] != "" {
				configText = "?"
			}

			if maintenance {
				badge = "MAINT"
			}

			cursor := " "
			if i == m.appCursor {
				cursor = "›"
			}
			plain := cursor + " " + padRight(clip(name, nameW-1), nameW)
			if showBadge {
				plain += padRight(badge, badgeW)
			}
			if showType {
				plain += padRight(typ, typeW)
			}
			plain += padRight(clip(current, currentW-1), currentW)
			if showPrevious {
				plain += padRight(clip(previous, previousW-1), previousW)
			}
			plain += padRight(clip(configText, configW-1), configW)
			plain += padRight(clip(health, healthW-1), healthW)
			if showDomains {
				plain += clip(domains, domainsW)
			}
			if i == m.appCursor {
				body = append(body, styleSelection.Render(fit(plain, inner)))
				continue
			}
			line := styleAccent.Render(cursor+" ") + styleText.Render(padRight(clip(name, nameW-1), nameW))
			if showBadge {
				if badge != "" {
					line += badgeStyle(tintWarning, colWarning).Render(padRight(badge, badgeW))
				} else {
					line += strings.Repeat(" ", badgeW)
				}
			}
			if showType {
				line += styleMuted.Render(padRight(typ, typeW))
			}
			line += styleText.Render(padRight(clip(current, currentW-1), currentW))
			if showPrevious {
				line += styleMuted.Render(padRight(clip(previous, previousW-1), previousW))
			}
			line += configStyle(configText).Render(padRight(clip(configText, configW-1), configW))
			line += colourFor(healthKind(health)).Render(padRight(clip(health, healthW-1), healthW))
			if showDomains {
				line += styleMuted.Render(clip(domains, domainsW))
			}
			body = append(body, line)
		}
	}
	return panel(fmt.Sprintf("Applications (%d)", len(entries)), strings.Join(body, "\n"), m.width, height, false)
}

func configStyle(state string) lipgloss.Style {
	switch state {
	case ops.VariancePending:
		return styleWarning
	case ops.VarianceNotDeployed:
		return styleMuted
	default:
		return styleText
	}
}

func displayAppValue(v string) string {
	if v == "" {
		return "-"
	}
	return v
}

func displayAppCurrent(st ops.AppStatus) string {
	if tag, ok := strings.CutPrefix(st.Ref, "release:"); ok {
		return tag
	}
	if st.SourceKind == "git" && len(st.Current) > 12 {
		return st.Current[:12]
	}
	return displayAppValue(st.Current)
}

func healthKind(health string) string {
	switch strings.ToLower(health) {
	case "healthy":
		return "success"
	case "starting", "unhealthy":
		return "warning"
	case "missing", "exited", "dead":
		return "error"
	case "not deployed":
		return "muted"
	}
	return "muted"
}

func (m *model) viewServerActions() string {
	body := make([]string, 0, len(serverActionDefs))
	inner := m.width - 2
	for i, def := range serverActionDefs {
		line := actionLine(def.key, def.label, def.desc, def.danger, i == m.serverActCur, inner)
		body = append(body, line)
	}
	return panel("Server actions", strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func (m *model) viewAppActions() string {
	defs := m.appActions()
	body := make([]string, 0, len(defs)+2)
	inner := m.width - 2
	config := m.configState(m.serverName, m.appName)
	if config == "" {
		config = "…"
	}
	health := "—"
	lastDeployed := "-"
	if st, ok := m.appStatus(m.serverName, m.appName); ok {
		health = displayAppValue(st.Health)
		lastDeployed = displayAppValue(st.LastDeployed)
	}
	header := styleMuted.Render("CONFIG ") + configStyle(config).Render(config) +
		styleMuted.Render("   HEALTH ") + colourFor(healthKind(health)).Render(health)
	body = append(body, header,
		styleMuted.Render("LAST DEPLOYED ")+styleText.Render(lastDeployed))
	for i, def := range defs {
		line := actionLine(def.key, def.label, def.desc, def.danger, i == m.appActCur, inner)
		body = append(body, line)
	}
	if len(defs) == 0 {
		body = append(body, styleError.Render("This app is no longer configured on the server."))
	}
	return panel("App actions · "+m.appName, strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func (m *model) viewAppEdit() string {
	body := make([]string, 0, len(appEditActionDefs))
	inner := m.width - 2
	for i, def := range appEditActionDefs {
		line := actionLine(def.key, def.label, def.desc, false, i == m.appEditCur, inner)
		body = append(body, line)
	}
	return panel("Edit app · "+m.appName, strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func actionLine(key, label, desc string, danger, selected bool, width int) string {
	keyW := 2
	labelW := 26
	if width < 60 {
		desc = ""
	}
	if width < 40 {
		labelW = width - keyW - 3
	}
	if desc != "" {
		available := width - 2 - keyW - labelW
		if available < 1 {
			desc = ""
		} else {
			desc = clip(desc, available)
		}
	}
	prefix := "  "
	if selected {
		prefix = "› "
	}
	plain := prefix + padRight(key, keyW) + padRight(label, labelW)
	if desc != "" {
		plain += desc
	}
	if selected {
		return styleSelection.Render(fit(plain, width))
	}
	labelStyle := styleText
	if danger {
		labelStyle = styleError
	}
	out := styleAccent.Render(prefix) + styleMuted.Render(padRight(key, keyW)) + labelStyle.Render(padRight(label, labelW))
	if desc != "" {
		out += styleMuted.Render(desc)
	}
	return out
}

func (m *model) viewOutput() string {
	entry := m.outputActivity()
	title := "Output"
	content := ""
	if entry != nil {
		title = entry.label + " · " + entry.req.Server
		if entry.state == runRunning {
			title += "  " + spinner(m.spinnerFrame) + " running"
		} else {
			title += "  · " + entry.state.String()
		}
		content = m.vp.View()
		if strings.TrimSpace(content) == "" && entry.state == runRunning {
			content = styleMuted.Render(spinner(m.spinnerFrame) + " starting…")
		}
	} else {
		content = styleMuted.Render("No run selected.")
	}
	return panel(title, content, m.width, m.bodyHeight(), true)
}

func (m *model) viewDeployPick() string {
	inner := m.width - 2
	if m.pickReleaseTag != "" {
		body := []string{"Release " + m.pickReleaseTag, ""}
		switch {
		case m.pickAssetLoad:
			body = append(body, styleAccent.Render(spinner(m.spinnerFrame)+" loading release assets…"))
		case m.pickAssetErr != "":
			body = append(body, styleWarning.Render(clip("Could not load assets: "+m.pickAssetErr, inner-2)))
			body = append(body, "")
		}
		if !m.pickAssetLoad && m.pickAssetsReady {
			choices := []string{"Build source at " + m.pickReleaseTag}
			for _, a := range m.pickAssets {
				choices = append(choices, "Use asset "+a.Name)
			}
			start := windowStart(m.pickChoiceCur, len(choices), max(1, m.bodyHeight()-6))
			for i := start; i < len(choices) && i < start+max(1, m.bodyHeight()-6); i++ {
				plain := cursorFor(i == m.pickChoiceCur) + " " + choices[i]
				if i == m.pickChoiceCur {
					body = append(body, styleSelection.Render(fit(plain, inner)))
				} else {
					body = append(body, styleText.Render(fit(plain, inner)))
				}
			}
		}
		return panel("Deploy "+m.pickApp, strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
	}
	tabs := "Commits   Releases"
	if m.pickTab == 0 {
		tabs = styleSelection.Render("Commits") + "   " + styleMuted.Render("Releases")
	} else {
		tabs = styleMuted.Render("Commits") + "   " + styleSelection.Render("Releases")
	}
	body := []string{fit("  "+tabs, inner), ""}
	tab := m.pickTab
	switch {
	case m.pickLoading[tab]:
		body = append(body, styleAccent.Render(spinner(m.spinnerFrame)+" loading…"))
	case m.pickErr[tab] != "":
		body = append(body, styleError.Render(clip(m.pickErr[tab], inner-2)))
		if m.pickHostKey != nil {
			body = append(body, styleMuted.Render("t  trust "+m.pickHostKey.Host))
		}
	}
	rows := max(1, m.bodyHeight()-6)
	if tab == 0 {
		if !m.pickLoading[tab] && len(m.pickCommits) == 0 && m.pickErr[tab] == "" {
			body = append(body, styleMuted.Render("No commits on the default branch."))
		}
		st, _ := m.appStatus(m.pickServer, m.pickApp)
		start := windowStart(m.pickCursor, len(m.pickCommits), rows)
		for i := start; i < len(m.pickCommits) && i < start+rows; i++ {
			c := m.pickCommits[i]
			marker := ""
			if ops.GitVersionCommit(st.Current) == c.SHA {
				marker = "  current"
			}
			subject := strings.Join(strings.Fields(ansi.Strip(c.Subject)), " ")
			plain := fmt.Sprintf("%s %-9s %-12s %s", cursorFor(i == m.pickCursor), c.Short, c.Time.Format("2006-01-02"), clip(subject, inner-44)+marker)
			if i == m.pickCursor {
				body = append(body, styleSelection.Render(fit(plain, inner)))
			} else {
				body = append(body, styleText.Render(fit(plain, inner)))
			}
		}
	} else {
		if !m.pickLoading[tab] && len(m.pickReleases) == 0 && m.pickErr[tab] == "" {
			body = append(body, styleMuted.Render("No published releases."))
		}
		st, _ := m.appStatus(m.pickServer, m.pickApp)
		start := windowStart(m.pickCursor, len(m.pickReleases), rows)
		for i := start; i < len(m.pickReleases) && i < start+rows; i++ {
			r := m.pickReleases[i]
			label := r.Tag
			if r.Name != "" && r.Name != r.Tag {
				label += "  " + strings.Join(strings.Fields(ansi.Strip(r.Name)), " ")
			}
			if r.Latest {
				label += "  latest"
			}
			if st.Ref == "release:"+r.Tag || strings.HasPrefix(st.Ref, "release:"+r.Tag+":") {
				label += "  current"
			}
			plain := fmt.Sprintf("%s %-18s %-12s %s", cursorFor(i == m.pickCursor), clip(label, 46), r.Published.Format("2006-01-02"), "")
			plain = strings.TrimRight(plain, " ")
			if i == m.pickCursor {
				body = append(body, styleSelection.Render(fit(plain, inner)))
			} else {
				body = append(body, styleText.Render(fit(plain, inner)))
			}
		}
	}
	return panel("Deploy "+m.pickApp, strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func (m *model) viewCompare() string {
	content := m.vp.View()
	if strings.TrimSpace(content) == "" {
		content = styleMuted.Render("No differences.")
	}
	return panel("Compare · "+m.appName+" · running → desired", content, m.width, m.bodyHeight(), true)
}

func (m *model) viewRestorePick() string {
	var body []string
	inner := m.width - 2
	if m.backupsLoading {
		body = append(body, styleAccent.Render(spinner(m.spinnerFrame)+" loading backups…"))
	} else if m.backupsErr != "" {
		body = append(body, styleError.Render(m.backupsErr))
		body = append(body, "")
	}
	if !m.backupsLoading {
		if len(m.backups) == 0 && m.backupsErr == "" {
			body = append(body, styleMuted.Render("No stored backups for "+m.backupsApp+"."))
		}
		for i, entry := range m.backups {
			plain := fmt.Sprintf("%-2s %-46s %8s  %s", cursorFor(i == m.backupCursor), filepathBase(entry.Path), humanSize(entry.Size), entry.ModTime.Format("2006-01-02 15:04"))
			if i == m.backupCursor {
				body = append(body, styleSelection.Render(fit(plain, inner)))
			} else {
				body = append(body, styleText.Render(fit("  "+filepathBase(entry.Path)+"  "+humanSize(entry.Size)+"  "+entry.ModTime.Format("2006-01-02 15:04"), inner)))
			}
		}
		localIndex := len(m.backups)
		plain := cursorFor(m.backupCursor == localIndex) + " Enter a local path…"
		if m.backupCursor == localIndex {
			body = append(body, styleSelection.Render(fit(plain, inner)))
		} else {
			body = append(body, styleMuted.Render("  Enter a local path…"))
		}
	}
	return panel("Restore "+m.backupsApp, strings.Join(body, "\n"), m.width, m.bodyHeight(), false)
}

func cursorFor(selected bool) string {
	if selected {
		return "›"
	}
	return " "
}

func filepathBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func (m *model) viewForm() string {
	f := m.form
	content := ""
	if f.err != "" {
		content = styleError.Render(f.err) + "\n\n"
	}
	if f.saving {
		content += styleMuted.Render(spinner(m.spinnerFrame)+" saving…") + "\n\n"
	}
	if f.form != nil {
		content += f.form.View()
	}
	body := lipgloss.Place(m.width, m.bodyHeight(), lipgloss.Center, lipgloss.Center,
		panel(f.title, content, m.formWidth()+2, m.bodyHeight(), true))
	return body
}

func (m *model) viewConfirm() string {
	c := m.confirm
	width := 60
	if width > m.width-8 {
		width = m.width - 8
	}
	if width < 30 {
		width = 30
	}
	content := wrapText(c.body, width-4)
	footer := "Enter/y confirm   ·   Esc/n cancel"
	if c.ack {
		footer = "Enter to close"
	} else if c.scrollable {
		footer = "↑/↓ scroll   ·   Enter/y approve and deploy   ·   Esc/n cancel"
	} else if c.yesHint != "" || c.noHint != "" {
		yes, no := "confirm", "cancel"
		if c.yesHint != "" {
			yes = c.yesHint
		}
		if c.noHint != "" {
			no = c.noHint
		}
		footer = "Enter/y " + yes + "   ·   Esc/n " + no
	}
	if c.trustHost != "" {
		footer = "t trust " + c.trustHost + "   ·   " + footer
	}
	lines := append([]string{}, content...)
	if c.scrollable {
		script := strings.Split(c.script, "\n")
		visible := m.bodyHeight() - 4 - len(lines)
		if visible < 3 {
			visible = 3
		}
		start := c.scroll
		if start < 0 {
			start = 0
		}
		if start > len(script)-1 {
			start = len(script) - 1
		}
		end := start + visible
		if end > len(script) {
			end = len(script)
		}
		lines = append(lines, "")
		for _, line := range script[start:end] {
			lines = append(lines, styleMuted.Render(clip(line, width-4)))
		}
		if start > 0 || end < len(script) {
			lines = append(lines, styleMuted.Render(fmt.Sprintf("lines %d-%d of %d", start+1, end, len(script))))
		}
	}
	lines = append(lines, "", styleMuted.Render(footer))
	body := lipgloss.Place(m.width, m.bodyHeight(), lipgloss.Center, lipgloss.Center,
		panel(c.title, strings.Join(lines, "\n"), width, 0, true))
	return body
}
