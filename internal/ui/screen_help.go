package ui

// viewHelp renders a full, scrollable reference of every keybinding in the
// app, grouped by screen. Shown on "?" from anywhere, dismissed by esc/?/q;
// any other key scrolls it (up/down, pgup/pgdown, etc.).
func (a *App) viewHelp() string {
	s := a.renderHeader("help") + "\n\n"
	s += a.helpViewport.View()
	s += renderFooter("↑/↓, pgup/pgdn: scroll   esc, ?, q: close")
	return s
}

func helpText() string {
	s := labelStyle.Render("Global") + "\n"
	s += "  ?              show/hide this help\n"
	s += "  ctrl+c         quit\n\n"

	s += labelStyle.Render("Connect") + "\n"
	s += "  (type)         filter the *.properties files found in the current directory\n"
	s += "  ↓/ctrl+n, ↑/ctrl+p   move the selection\n"
	s += "  enter          connect using the selected file\n"
	s += "  esc            quit\n\n"

	s += labelStyle.Render("Consumer groups") + "\n"
	s += "  enter, v       view a group's offsets\n"
	s += "  c              copy/shift/reset offsets into another group, using this group as the source\n"
	s += "  i              same, sourced from a previously exported JSON file\n"
	s += "  n              insert offsets directly, no source (reset-to-earliest/latest only)\n"
	s += "  d              delete this group (blocked if it has active consumers)\n"
	s += "  r              refresh\n"
	s += "  /              filter the list\n"
	s += "  esc            disconnect, back to the connect screen\n\n"

	s += labelStyle.Render("Group detail") + "\n"
	s += "  e              export the shown offsets to a JSON file\n"
	s += "  b, esc         back to the group list\n\n"

	s += labelStyle.Render("Export / import-from-file path prompts") + "\n"
	s += "  enter          confirm\n"
	s += "  esc            cancel\n\n"

	s += labelStyle.Render("Delete confirmation") + "\n"
	s += "  y, enter       confirm delete\n"
	s += "  n, esc         cancel\n\n"

	s += labelStyle.Render("Copy/import wizard — target group") + "\n"
	s += "  When existing groups are on the cluster, first choose between:\n"
	s += "    enter          choose existing group, or create new group\n"
	s += "    esc            cancel\n"
	s += "  Choose existing group:\n"
	s += "    ↑/↓            move the selection\n"
	s += "    enter          continue with the highlighted group\n"
	s += "    esc            back to the choice\n"
	s += "  Create new group (or straight here if no groups exist yet):\n"
	s += "    (type)         the new group's name — Kafka creates it on first commit\n"
	s += "    enter          continue to topic selection\n"
	s += "    esc            back to the choice (or cancel, if there was no choice)\n\n"

	s += labelStyle.Render("Copy/import wizard — topics") + "\n"
	s += "  space          toggle the highlighted topic (selected topics move to the top, both\n"
	s += "                 groups stay alphabetical)\n"
	s += "  a              toggle all\n"
	s += "  /              filter the list\n"
	s += "  enter          continue\n"
	s += "  esc            cancel\n\n"

	s += labelStyle.Render("Copy/import wizard — mode") + "\n"
	s += "  enter          select (Copy/Shift only appear when there's a source to use)\n"
	s += "  esc            back\n\n"

	s += labelStyle.Render("Plan preview") + "\n"
	s += "  x              execute the plan\n"
	s += "  s              save the plan to a JSON file instead (dry-run export)\n"
	s += "  b, esc         cancel\n"

	return s
}
