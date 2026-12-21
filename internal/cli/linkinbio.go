package cli

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newLinkInBioCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "linkinbio",
		Short: "Manage Link in Bio pages",
	}
	cmd.AddCommand(
		a.newLinkInBioGetCmd(),
		a.newLinkInBioCreateCmd(),
		a.newLinkInBioProfileCmd(),
		a.newLinkInBioAddLinkCmd(),
		a.newLinkInBioEditLinkCmd(),
		a.newLinkInBioDeleteLinkCmd(),
		a.newLinkInBioReorderLinksCmd(),
		a.newLinkInBioSocialsCmd(),
		a.newLinkInBioAppearanceCmd(),
		a.newLinkInBioSettingsCmd(),
	)
	return cmd
}

func linkInBioText(s *string) string {
	if s == nil || *s == "" {
		return "-"
	}
	return *s
}

func linkInBioInt(i *int) string {
	if i == nil {
		return "-"
	}
	return strconv.Itoa(*i)
}

func linkInBioTable(p *porkbun.LinkInBio) *Table {
	t := &Table{Columns: []string{"FIELD", "VALUE"}}
	t.AddRow("domain", p.Domain)
	t.AddRow("url", p.URL)
	t.AddRow("delivery", p.Delivery)
	t.AddRow("status", p.Status)
	t.AddRow("plan", fmt.Sprintf("%s (%s)", p.Plan.Name, p.Plan.SKU))
	t.AddRow("links", fmt.Sprintf("%d/%d", p.LinkCount, p.Features.MaxLinks))
	t.AddRow("title", linkInBioText(p.Profile.Title))
	t.AddRow("bio", linkInBioText(p.Profile.Bio))
	t.AddRow("avatar", linkInBioText(p.Profile.AvatarURL))
	location := p.Socials.Location
	if location == "" {
		location = "-"
	}
	t.AddRow("socials", location)
	for _, s := range []struct {
		name string
		val  *string
	}{
		{"email", p.Socials.Email},
		{"instagram", p.Socials.Instagram},
		{"facebook", p.Socials.Facebook},
		{"tiktok", p.Socials.TikTok},
		{"youtube", p.Socials.YouTube},
		{"twitter", p.Socials.Twitter},
		{"linkedin", p.Socials.LinkedIn},
	} {
		if s.val != nil && *s.val != "" {
			t.AddRow("social "+s.name, *s.val)
		}
	}
	t.AddRow("appearance", fmt.Sprintf("preset=%s font=%s button=%s radius=%s align=%s",
		linkInBioText(p.Appearance.Preset),
		linkInBioText(p.Appearance.FontFamily),
		linkInBioText(p.Appearance.ButtonStyle),
		linkInBioInt(p.Appearance.Radius),
		linkInBioText(p.Appearance.TextAlign),
	))
	t.AddRow("sensitive-content", linkInBioText(p.Settings.SensitiveContent))
	for _, l := range p.Links {
		t.AddRow(fmt.Sprintf("link %d", l.ID), fmt.Sprintf("%s [%s] position=%d enabled=%s url=%s", l.Title, l.Type, l.Position, boolStr(l.Enabled), linkInBioText(l.URL)))
	}
	t.AddRow("editor", p.EditorURL)
	return t
}

func linkInBioSetOpt[T any](dst *porkbun.LinkInBioOpt[T], cmd *cobra.Command, valueFlag, clearFlag string, value T) error {
	fl := cmd.Flags()
	clear, err := fl.GetBool(clearFlag)
	if err != nil {
		return err
	}
	set := fl.Changed(valueFlag)
	if clear && set {
		return fmt.Errorf("cannot use --%s and --%s together", valueFlag, clearFlag)
	}
	if clear {
		dst.SetNull()
	} else if set {
		dst.SetValue(value)
	}
	return nil
}

func linkInBioProtectionFromFlags(cmd *cobra.Command, typ, value, explanation string) (*porkbun.LinkInBioProtection, error) {
	fl := cmd.Flags()
	anySet := fl.Changed("protection-type") || fl.Changed("protection-value") || fl.Changed("protection-explanation")
	if !anySet {
		return nil, nil
	}
	if typ == "" {
		return nil, errors.New("--protection-type is required when setting protection fields")
	}
	p := &porkbun.LinkInBioProtection{Type: typ}
	if fl.Changed("protection-value") {
		p.Value = ptr(value)
	}
	if fl.Changed("protection-explanation") {
		p.Explanation = ptr(explanation)
	}
	return p, nil
}

func linkInBioParseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid link id %q: %w", raw, err)
	}
	return id, nil
}

func (a *App) newLinkInBioGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <domain>",
		Short: "Show a domain's Link in Bio page",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio get example.com\n" +
			"  porctl linkinbio get example.com -o json",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			page, err := a.client().LinkInBio.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return a.emit(cmd, page, linkInBioTable(page), "")
		},
	}
}

func (a *App) newLinkInBioCreateCmd() *cobra.Command {
	registerMutating("linkinbio create")
	var agree, dryRun bool
	c := &cobra.Command{
		Use:   "create <domain>",
		Short: "Turn on a free Link in Bio page",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio create example.com\n" +
			"  porctl linkinbio create example.com --agree-to-nameserver-change",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			page, err := a.client().LinkInBio.Create(cmd.Context(), args[0], porkbun.LinkInBioCreateInput{
				AgreeToNameserverChange: agree,
				DryRun:                  dryRun,
			})
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("Turned on Link in Bio for %s at %s", args[0], page.URL)
			if dryRun {
				msg = fmt.Sprintf("Dry run: Link in Bio creation for %s is valid", args[0])
			}
			return a.success(cmd, msg, map[string]any{
				"status":    "success",
				"domain":    args[0],
				"dryRun":    dryRun,
				"linkInBio": page,
			})
		},
	}
	f := c.Flags()
	f.BoolVar(&agree, "agree-to-nameserver-change", false, "agree to switch the domain to Porkbun nameservers if needed")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioProfileCmd() *cobra.Command {
	registerMutating("linkinbio profile")
	var title, bio, avatar string
	var clearAvatar, dryRun bool
	c := &cobra.Command{
		Use:   "profile <domain>",
		Short: "Update the page title, bio, and avatar",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio profile example.com --title \"Jane Baker\"\n" +
			"  porctl linkinbio profile example.com --bio \"\" --clear-avatar",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			fl := cmd.Flags()
			if clearAvatar && fl.Changed("avatar") {
				return errors.New("cannot use --avatar and --clear-avatar together")
			}
			in := porkbun.LinkInBioProfileInput{DryRun: dryRun}
			if fl.Changed("title") {
				in.Title = ptr(title)
			}
			if fl.Changed("bio") {
				in.Bio = ptr(bio)
			}
			if clearAvatar {
				in.Avatar.SetNull()
			} else if fl.Changed("avatar") {
				in.Avatar.SetValue(avatar)
			}
			page, err := a.client().LinkInBio.UpdateProfile(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated Link in Bio profile for %s", args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "linkInBio": page})
		},
	}
	f := c.Flags()
	f.StringVar(&title, "title", "", "page title (empty string removes it)")
	f.StringVar(&bio, "bio", "", "page bio (empty string removes it)")
	f.StringVar(&avatar, "avatar", "", "avatar as base64 JPEG/PNG or a data: URL")
	f.BoolVar(&clearAvatar, "clear-avatar", false, "remove the avatar")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioAddLinkCmd() *cobra.Command {
	registerMutating("linkinbio add-link")
	var (
		typ, title, url, position            string
		startDate, endDate, animation        string
		protType, protValue, protExplanation string
		enabled, dryRun                      bool
	)
	c := &cobra.Command{
		Use:   "add-link <domain>",
		Short: "Add a link, featured link, or category heading",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio add-link example.com --title \"Shop my store\" --url https://example.com/shop\n" +
			"  porctl linkinbio add-link example.com --type category --title \"Socials\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			fl := cmd.Flags()
			in := porkbun.LinkInBioLinkInput{Title: title, DryRun: dryRun}
			if fl.Changed("type") {
				in.Type = typ
			}
			if fl.Changed("url") {
				in.URL = url
			}
			if fl.Changed("enabled") {
				in.Enabled = ptr(enabled)
			}
			if fl.Changed("position") {
				in.Position = position
			}
			if fl.Changed("start-date") {
				in.StartDate.SetValue(startDate)
			}
			if fl.Changed("end-date") {
				in.EndDate.SetValue(endDate)
			}
			if fl.Changed("animation") {
				in.Animation.SetValue(animation)
			}
			prot, err := linkInBioProtectionFromFlags(cmd, protType, protValue, protExplanation)
			if err != nil {
				return err
			}
			if prot != nil {
				in.Protection.SetValue(*prot)
			}
			res, err := a.client().LinkInBio.AddLink(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Added link %d to %s", res.Link.ID, args[0]),
				map[string]any{
					"status":    "success",
					"domain":    args[0],
					"dryRun":    dryRun,
					"id":        res.Link.ID,
					"link":      res.Link,
					"linkInBio": res.LinkInBio,
				})
		},
	}
	f := c.Flags()
	f.StringVar(&typ, "type", "", "link type: link|featured|category (default: link)")
	f.StringVar(&title, "title", "", "text shown on the button or heading (required)")
	f.StringVar(&url, "url", "", "destination URL (not for a category)")
	f.BoolVar(&enabled, "enabled", true, "whether the link is shown")
	f.StringVar(&position, "position", "", "where to add the link: top|bottom (default: bottom)")
	f.StringVar(&startDate, "start-date", "", "show from this time: YYYY-MM-DD or ISO 8601 (paid plans)")
	f.StringVar(&endDate, "end-date", "", "hide after this time: YYYY-MM-DD or ISO 8601 (paid plans)")
	f.StringVar(&animation, "animation", "", "link animation: pulse|bounce|shake (paid plans)")
	f.StringVar(&protType, "protection-type", "", "protection type: code|birthday|sensitive")
	f.StringVar(&protValue, "protection-value", "", "passcode or minimum age (18, 21, 25)")
	f.StringVar(&protExplanation, "protection-explanation", "", "text shown to the visitor before the link opens")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	_ = c.MarkFlagRequired("title")
	return c
}

func (a *App) newLinkInBioEditLinkCmd() *cobra.Command {
	registerMutating("linkinbio edit-link")
	var (
		typ, title, url                      string
		startDate, endDate, animation        string
		protType, protValue, protExplanation string
		clearStartDate, clearEndDate         bool
		clearAnimation, clearProtection      bool
		enabled, dryRun                      bool
	)
	c := &cobra.Command{
		Use:   "edit-link <domain> <id>",
		Short: "Edit a link on a Link in Bio page",
		Args:  cobra.ExactArgs(2),
		Example: "  porctl linkinbio edit-link example.com 1292105 --title \"My shop\"\n" +
			"  porctl linkinbio edit-link example.com 1292105 --enabled=false\n" +
			"  porctl linkinbio edit-link example.com 1292105 --clear-start-date --clear-protection",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := linkInBioParseID(args[1])
			if err != nil {
				return err
			}
			fl := cmd.Flags()
			in := porkbun.LinkInBioEditLinkInput{ID: id, DryRun: dryRun}
			if fl.Changed("type") {
				in.Type = ptr(typ)
			}
			if fl.Changed("title") {
				in.Title = ptr(title)
			}
			if fl.Changed("url") {
				in.URL = ptr(url)
			}
			if fl.Changed("enabled") {
				in.Enabled = ptr(enabled)
			}
			if err := linkInBioSetOpt(&in.StartDate, cmd, "start-date", "clear-start-date", startDate); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.EndDate, cmd, "end-date", "clear-end-date", endDate); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.Animation, cmd, "animation", "clear-animation", animation); err != nil {
				return err
			}
			prot, err := linkInBioProtectionFromFlags(cmd, protType, protValue, protExplanation)
			if err != nil {
				return err
			}
			if clearProtection {
				if prot != nil {
					return errors.New("cannot use --clear-protection with protection flags")
				}
				in.Protection.SetNull()
			} else if prot != nil {
				in.Protection.SetValue(*prot)
			}
			res, err := a.client().LinkInBio.EditLink(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated link %d on %s", id, args[0]),
				map[string]any{
					"status":    "success",
					"domain":    args[0],
					"dryRun":    dryRun,
					"id":        id,
					"link":      res.Link,
					"linkInBio": res.LinkInBio,
				})
		},
	}
	f := c.Flags()
	f.StringVar(&typ, "type", "", "link type: link|featured|category")
	f.StringVar(&title, "title", "", "text shown on the button or heading")
	f.StringVar(&url, "url", "", "destination URL (not for a category)")
	f.BoolVar(&enabled, "enabled", true, "whether the link is shown")
	f.StringVar(&startDate, "start-date", "", "show from this time: YYYY-MM-DD or ISO 8601 (paid plans)")
	f.BoolVar(&clearStartDate, "clear-start-date", false, "clear the start date")
	f.StringVar(&endDate, "end-date", "", "hide after this time: YYYY-MM-DD or ISO 8601 (paid plans)")
	f.BoolVar(&clearEndDate, "clear-end-date", false, "clear the end date")
	f.StringVar(&animation, "animation", "", "link animation: pulse|bounce|shake (paid plans)")
	f.BoolVar(&clearAnimation, "clear-animation", false, "remove the animation")
	f.StringVar(&protType, "protection-type", "", "protection type: code|birthday|sensitive")
	f.StringVar(&protValue, "protection-value", "", "passcode or minimum age (18, 21, 25)")
	f.StringVar(&protExplanation, "protection-explanation", "", "text shown to the visitor before the link opens")
	f.BoolVar(&clearProtection, "clear-protection", false, "remove the protection")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioDeleteLinkCmd() *cobra.Command {
	registerMutating("linkinbio delete-link")
	var yes, dryRun bool
	c := &cobra.Command{
		Use:     "delete-link <domain> <id>",
		Aliases: []string{"rm-link"},
		Short:   "Delete a link from a Link in Bio page",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			id, err := linkInBioParseID(args[1])
			if err != nil {
				return err
			}
			if !yes {
				if !isInteractive() {
					return errors.New("refusing to delete without --yes (non-interactive session)")
				}
				ok, err := confirm(cmd, fmt.Sprintf("Delete Link in Bio link %d on %s?", id, args[0]))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			page, err := a.client().LinkInBio.DeleteLink(cmd.Context(), args[0], porkbun.LinkInBioDeleteLinkInput{
				ID:     id,
				DryRun: dryRun,
			})
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Deleted link %d from %s", id, args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "id": id, "linkInBio": page})
		},
	}
	f := c.Flags()
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioReorderLinksCmd() *cobra.Command {
	registerMutating("linkinbio reorder-links")
	var dryRun bool
	c := &cobra.Command{
		Use:     "reorder-links <domain> <id>...",
		Short:   "Reorder links on a Link in Bio page",
		Args:    cobra.MinimumNArgs(2),
		Example: "  porctl linkinbio reorder-links example.com 3 1 2",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			ids := make([]int, 0, len(args)-1)
			for _, raw := range args[1:] {
				id, err := linkInBioParseID(raw)
				if err != nil {
					return err
				}
				ids = append(ids, id)
			}
			page, err := a.client().LinkInBio.ReorderLinks(cmd.Context(), args[0], porkbun.LinkInBioReorderInput{
				IDs:    ids,
				DryRun: dryRun,
			})
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Reordered %d link(s) on %s", len(ids), args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "ids": ids, "linkInBio": page})
		},
	}
	c.Flags().BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioSocialsCmd() *cobra.Command {
	registerMutating("linkinbio socials")
	var location, email, instagram, facebook, tiktok, youtube, twitter, linkedin string
	var dryRun bool
	c := &cobra.Command{
		Use:   "socials <domain>",
		Short: "Update the page's social icons",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio socials example.com --location top --instagram janebakes --email jane@example.com\n" +
			"  porctl linkinbio socials example.com --twitter \"\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			fl := cmd.Flags()
			in := porkbun.LinkInBioSocialsInput{DryRun: dryRun}
			if fl.Changed("location") {
				in.Location = location
			}
			socials := map[string]*string{}
			for _, sf := range []struct {
				flag string
				key  string
				val  string
			}{
				{"email", "email", email},
				{"instagram", "instagram", instagram},
				{"facebook", "facebook", facebook},
				{"tiktok", "tiktok", tiktok},
				{"youtube", "youtube", youtube},
				{"twitter", "twitter", twitter},
				{"linkedin", "linkedin", linkedin},
			} {
				if fl.Changed(sf.flag) {
					socials[sf.key] = ptr(sf.val)
				}
			}
			if len(socials) > 0 {
				in.Socials = socials
			}
			page, err := a.client().LinkInBio.UpdateSocials(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated Link in Bio socials for %s", args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "linkInBio": page})
		},
	}
	f := c.Flags()
	f.StringVar(&location, "location", "", "where to show the icons: top|bottom")
	f.StringVar(&email, "email", "", "email handle or URL (empty string removes it)")
	f.StringVar(&instagram, "instagram", "", "Instagram handle or URL (empty string removes it)")
	f.StringVar(&facebook, "facebook", "", "Facebook handle or URL (empty string removes it)")
	f.StringVar(&tiktok, "tiktok", "", "TikTok handle or URL (empty string removes it)")
	f.StringVar(&youtube, "youtube", "", "YouTube handle or URL (empty string removes it)")
	f.StringVar(&twitter, "twitter", "", "Twitter/X handle or URL (empty string removes it)")
	f.StringVar(&linkedin, "linkedin", "", "LinkedIn handle or URL (empty string removes it)")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioAppearanceCmd() *cobra.Command {
	registerMutating("linkinbio appearance")
	var (
		preset, fontFamily, buttonStyle         string
		pageBackgroundMode, textAlign           string
		pageBackgroundColor                     string
		pageBackgroundColor2, pageColor         string
		boxBackgroundColor, borderColor         string
		radius                                  int
		clearPreset, clearFontFamily            bool
		clearButtonStyle, clearRadius           bool
		clearPageBackgroundMode, clearTextAlign bool
		clearPageBackgroundColor                bool
		clearPageBackgroundColor2               bool
		clearPageColor, clearBoxBackgroundColor bool
		clearBorderColor, dryRun                bool
	)
	c := &cobra.Command{
		Use:   "appearance <domain>",
		Short: "Update the page appearance",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio appearance example.com --preset ocean --radius 16\n" +
			"  porctl linkinbio appearance example.com --clear-preset --page-color \"#1b5a8a\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			in := porkbun.LinkInBioAppearanceInput{DryRun: dryRun}
			if err := linkInBioSetOpt(&in.Preset, cmd, "preset", "clear-preset", preset); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.FontFamily, cmd, "font-family", "clear-font-family", fontFamily); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.ButtonStyle, cmd, "button-style", "clear-button-style", buttonStyle); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.Radius, cmd, "radius", "clear-radius", radius); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.PageBackgroundMode, cmd, "page-background-mode", "clear-page-background-mode", pageBackgroundMode); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.TextAlign, cmd, "text-align", "clear-text-align", textAlign); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.PageBackgroundColor, cmd, "page-background-color", "clear-page-background-color", pageBackgroundColor); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.PageBackgroundColor2, cmd, "page-background-color2", "clear-page-background-color2", pageBackgroundColor2); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.PageColor, cmd, "page-color", "clear-page-color", pageColor); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.BoxBackgroundColor, cmd, "box-background-color", "clear-box-background-color", boxBackgroundColor); err != nil {
				return err
			}
			if err := linkInBioSetOpt(&in.BorderColor, cmd, "border-color", "clear-border-color", borderColor); err != nil {
				return err
			}
			page, err := a.client().LinkInBio.UpdateAppearance(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated Link in Bio appearance for %s", args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "linkInBio": page})
		},
	}
	f := c.Flags()
	f.StringVar(&preset, "preset", "", "appearance preset: classic|ocean|midnight|paper|forest|sunset")
	f.BoolVar(&clearPreset, "clear-preset", false, "reset the preset to the editor default")
	f.StringVar(&fontFamily, "font-family", "", "font family: inter|poppins|lora|mono|serif")
	f.BoolVar(&clearFontFamily, "clear-font-family", false, "reset the font family to the editor default")
	f.StringVar(&buttonStyle, "button-style", "", "button style: classic|pill|floating|hardShadow")
	f.BoolVar(&clearButtonStyle, "clear-button-style", false, "reset the button style to the editor default")
	f.IntVar(&radius, "radius", 0, "button corner radius in pixels (0-50)")
	f.BoolVar(&clearRadius, "clear-radius", false, "reset the radius to the editor default")
	f.StringVar(&pageBackgroundMode, "page-background-mode", "", "page background mode: solid|gradient")
	f.BoolVar(&clearPageBackgroundMode, "clear-page-background-mode", false, "reset the page background mode to the editor default")
	f.StringVar(&textAlign, "text-align", "", "text alignment: left|center|right")
	f.BoolVar(&clearTextAlign, "clear-text-align", false, "reset the text alignment to the editor default")
	f.StringVar(&pageBackgroundColor, "page-background-color", "", "page background colour, e.g. #1b5a8a")
	f.BoolVar(&clearPageBackgroundColor, "clear-page-background-color", false, "reset the page background colour to the editor default")
	f.StringVar(&pageBackgroundColor2, "page-background-color2", "", "second gradient colour, e.g. #1b5a8a")
	f.BoolVar(&clearPageBackgroundColor2, "clear-page-background-color2", false, "reset the second gradient colour to the editor default")
	f.StringVar(&pageColor, "page-color", "", "page text colour, e.g. #1b5a8a")
	f.BoolVar(&clearPageColor, "clear-page-color", false, "reset the page text colour to the editor default")
	f.StringVar(&boxBackgroundColor, "box-background-color", "", "button background colour, e.g. #1b5a8a")
	f.BoolVar(&clearBoxBackgroundColor, "clear-box-background-color", false, "reset the button background colour to the editor default")
	f.StringVar(&borderColor, "border-color", "", "border colour, e.g. #1b5a8a")
	f.BoolVar(&clearBorderColor, "clear-border-color", false, "reset the border colour to the editor default")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}

func (a *App) newLinkInBioSettingsCmd() *cobra.Command {
	registerMutating("linkinbio settings")
	var (
		sensitiveContent                   string
		googleAnalyticsID, facebookPixelID string
		twitterPixelID, tikTokPixelID      string
		utmSource, utmMedium               string
		clearSensitiveContent, dryRun      bool
	)
	c := &cobra.Command{
		Use:   "settings <domain>",
		Short: "Update page settings and analytics IDs",
		Args:  cobra.ExactArgs(1),
		Example: "  porctl linkinbio settings example.com --sensitive-content 18\n" +
			"  porctl linkinbio settings example.com --google-analytics-id G-ABC123 --utm-source bio",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			fl := cmd.Flags()
			in := porkbun.LinkInBioSettingsInput{DryRun: dryRun}
			if err := linkInBioSetOpt(&in.SensitiveContent, cmd, "sensitive-content", "clear-sensitive-content", sensitiveContent); err != nil {
				return err
			}
			analytics := map[string]string{}
			for _, af := range []struct {
				flag string
				key  string
				val  string
			}{
				{"google-analytics-id", "googleAnalyticsId", googleAnalyticsID},
				{"facebook-pixel-id", "facebookPixelId", facebookPixelID},
				{"twitter-pixel-id", "twitterPixelId", twitterPixelID},
				{"tiktok-pixel-id", "tikTokPixelId", tikTokPixelID},
				{"utm-source", "utmSource", utmSource},
				{"utm-medium", "utmMedium", utmMedium},
			} {
				if fl.Changed(af.flag) {
					analytics[af.key] = af.val
				}
			}
			if len(analytics) > 0 {
				in.Analytics = analytics
			}
			page, err := a.client().LinkInBio.UpdateSettings(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return a.success(cmd,
				fmt.Sprintf("Updated Link in Bio settings for %s", args[0]),
				map[string]any{"status": "success", "domain": args[0], "dryRun": dryRun, "linkInBio": page})
		},
	}
	f := c.Flags()
	f.StringVar(&sensitiveContent, "sensitive-content", "", "sensitive content check: generic|18|21|25")
	f.BoolVar(&clearSensitiveContent, "clear-sensitive-content", false, "turn off the sensitive content check")
	f.StringVar(&googleAnalyticsID, "google-analytics-id", "", "Google Analytics ID (empty string removes it)")
	f.StringVar(&facebookPixelID, "facebook-pixel-id", "", "Facebook Pixel ID (empty string removes it)")
	f.StringVar(&twitterPixelID, "twitter-pixel-id", "", "Twitter/X Pixel ID (empty string removes it)")
	f.StringVar(&tikTokPixelID, "tiktok-pixel-id", "", "TikTok Pixel ID (empty string removes it)")
	f.StringVar(&utmSource, "utm-source", "", "UTM source added to outgoing links (empty string removes it)")
	f.StringVar(&utmMedium, "utm-medium", "", "UTM medium added to outgoing links (empty string removes it)")
	f.BoolVar(&dryRun, "dry-run", false, "validate without applying")
	return c
}
