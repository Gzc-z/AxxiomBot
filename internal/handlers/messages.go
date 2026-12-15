// TODO: improve ts logic

package handlers

import (
	"log"
	"math/rand"
	"strings"
	"time"

	"axxiom/internal/interactions"
	"axxiom/internal/interactions/texts"

	"github.com/bwmarrin/discordgo"
)

var prefix = "."

type commands struct {
	cmds []string
	Type int
}

var BuiltInScripts = map[string]rulerHandler{
	"help":    texts.Help,
	"timer":   texts.Timer,
	"members": texts.Members,
	"color":   texts.RandomColor,
	"calc":    texts.Calc, // function disabled by now
	"catfact": texts.CatFacts,
	"random":  texts.Random,
	// "ping":    texts.Mine, // disabled by now
	"apostar": texts.Apostar,
}

type rulerHandler func(rule interactions.McRules)

func mcBuiltin(rules interactions.McRules) rulerHandler {
	cmd := rules.Args[0]
	switch any(rules).(type) {
	case interactions.McRules:
		return BuiltInScripts[cmd]
	}
	return nil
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

	rules := interactions.GetMCRules(s, m)
	rules.Args = args
	rules.LenArgs = len(args)
	rules.Ref = m.Reference()

	cmd := mcBuiltin(rules)
	if cmd == nil {
		return
	}
	cmd(rules)

	switch args[0] {
	case "time":
		time := time.Now().Format("15h : 04m : 05s")
		s.ChannelMessageSendReply(m.ChannelID, time, m.Reference())
	case "me":
		usr, _ := s.User(m.Author.ID)
		if rules.LenArgs != 2 {
			rules.Reply("usuário não encontrado")
			return
		}

		response := texts.UserResponse(usr)
		_, err := rules.SendComplex(response)
		if err != nil {
			log.Println("error sending message: ", err)
		}

	case "garçom":
		members, _ := s.GuildMembers(m.GuildID, "", 100)
		if len(members) == 0 {
			rules.Reply("não há membros no servidor")
			return
		}
		user := members[rand.Intn(len(members))]
		response := texts.MembersProfile(user)

		rules.Reply("trouxe cerveja pra <@%v> :)", m.Author.ID)
		rules.SendComplex(response)

	case "welcome":
		if rules.LenArgs == 2 {
			rules.Reply("wel come: " + args[1])
			return
		}
		usr, _ := s.User(m.Author.ID)
		rules.Reply("wel come: " + usr.GlobalName)

	case "banir", "ban":
		if rules.LenArgs != 2 {
			rules.Reply("use **.ban <usuário>**")
			return
		}
		rules.Reply(args[1] + " foi banido(a)")
	case "jogar":
		if rules.LenArgs != 2 {
			rules.Reply("use **.jogar <usuário>**")
			return
		}
		rules.Reply(args[1] + " joga com ele ae pô")
	}
}

func isImage(m *discordgo.MessageCreate) bool {
	for _, a := range m.Attachments {
		if a.ContentType != "" && strings.HasPrefix(a.ContentType, "image/") {
			return true
		}
	}
	return false
}
