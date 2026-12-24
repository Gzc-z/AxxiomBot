// TODO: improve ts logic

package handlers

import (
	"strings"

	"axxiom/internal/interactions"
	"axxiom/internal/interactions/texts"

	"github.com/bwmarrin/discordgo"
)

var prefix = "."

type (
	mcHandler func(rule interactions.McRules)
	mdHandler func(rule interactions.MdRules)
)

type commands struct {
	// idk how to proceed here
	// Type interactionType

	Name string
}

var BuiltInScripts = map[string]mcHandler{
	"help":    texts.Help,
	"timer":   texts.Timer,
	"members": texts.Members,
	"color":   texts.RandomColor,
	// "calc":    texts.Calc,
	"catfact": texts.CatFacts,
	"random":  texts.Random,
	// "ping":    texts.Mine,
	"apostar": texts.Apostar,
}

func MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.Bot {
		return
	} else if m.Content == "" {
		return
	} else if m.Content[0] != byte(prefix[0]) {
		return
	} else if isImage(m) {
		return
	} else if strings.Contains(m.Content, "@everyone") { // WARN: this way dont work properly
		return
	}

	// TODO: use flags in advantage of roles
	// roles := strings.Split(config.GetGuildID(), ",")
	// if !slices.Contains(roles, m.GuildID) {
	// 	return
	// }

	args := strings.Fields(strings.TrimPrefix(m.Content, prefix))
	if len(args) == 0 {
		return
	}

	rule := interactions.GetMCRules(s, m)
	rule.Args = args
	rule.LenArgs = len(args)
	rule.Ref = m.Reference()
	rule.Author = m.Author

	cmd := commands{
		Name: rule.Args[0],
	}

	if hdl := BuiltInScripts[cmd.Name]; hdl != nil {
		hdl(*rule)
		return
	}
	texts.Default(*rule)
}

func isImage(m *discordgo.MessageCreate) bool {
	for _, a := range m.Attachments {
		if a.ContentType != "" && strings.HasPrefix(a.ContentType, "image/") {
			return true
		}
	}
	return false
}
