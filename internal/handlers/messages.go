// TODO: improve ts logic

package handlers

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	ui "axxiom/internal/interactions/texts"

	"github.com/bwmarrin/discordgo"
)

var prefix = "."

type PingMine struct {
	Online bool
	Time   time.Duration
}

type model interface {
	send(string)
	reply(string, *discordgo.MessageReference)
}

type rules struct {
	// discordgo essential
	s *discordgo.Session
	m *discordgo.MessageCreate

	Args       []string
	ArgsLength int
}

func (r rules) send(msg string) {
	r.s.ChannelMessageSend(r.m.ChannelID, msg)
}
func (r rules) reply(msg string, ref *discordgo.MessageReference) {
	r.s.ChannelMessageSendReply(r.m.ChannelID, msg, ref)
}

var BuiltInScripts = map[string]func(){
	"timer":   Timer,
	"members": Members,
	"color":   RandomColor,
	"calc":    Calc,
	"catfact": CatFacts,
	"random":  Random,
	"ping":    Mine,
	"help":    Help,
	"apostar": Apostar,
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

	// roles := strings.Split(config.GetGuildID(), ",")
	// if !slices.Contains(roles, m.GuildID) {
	// 	return
	// }

	args := strings.Fields(strings.TrimPrefix(m.Content, prefix))
	if len(args) == 0 {
		return
	}

	cmd, exist := BuiltInScripts[args[0]]
	if exist {
		ctx := &Order{
			s:          s,
			m:          m,
			args:       args,
			argsLength: len(args),
		}
		cmd(ctx)
		return
	}

	//TODO: could make responsabilities by structs

	switch args[0] {
	case "ping":
		s.ChannelMessageSendReply(m.ChannelID, "pong", m.Reference())
	case "time":
		time := time.Now().Format("15h : 04m : 05s")
		s.ChannelMessageSendReply(m.ChannelID, time, m.Reference())
	case "me":
		usr, _ := s.User(m.Author.ID)
		if len(args) == 2 {
			var err error
			usr, err = s.User(args[1])
			if err != nil {
				s.ChannelMessageSendReply(m.ChannelID, "error: usuário não encontrado", m.Reference())
				return
			}
		}

		response := ui.UserResponse(usr)
		_, err := s.ChannelMessageSendComplex(m.ChannelID, response)
		if err != nil {
			log.Println("error sending message: ", err)
		}

	case "garçom":
		members, _ := s.GuildMembers(m.GuildID, "", 100)
		if len(members) == 0 {
			s.ChannelMessageSendReply(m.ChannelID, "não há membros no servidor", m.Reference())
			return
		}
		user := members[rand.Intn(len(members))]
		response := ui.MembersProfile(user)

		author := fmt.Sprintf("<@%s>", m.Author.ID)
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("%v 🤵‍♂️ \ntrouxe cerveja :)", author))
		s.ChannelMessageSendComplex(m.ChannelID, response)

	case "welcome":
		if len(args) == 2 {
			s.ChannelMessageSendReply(m.ChannelID, "wel come: "+args[1], m.Reference())
			return
		}
		usr, _ := s.User(m.Author.ID)
		s.ChannelMessageSendReply(m.ChannelID, "wel come: "+usr.GlobalName, m.Reference())

	case "banir", "ban":
		if len(args) != 2 {
			s.ChannelMessageSendReply(m.ChannelID, "use **.ban <usuário>**", m.Reference())
			return
		}
		s.ChannelMessageSendReply(m.ChannelID, args[1]+" foi banido(a)", m.Reference())
	case "jogar":
		if len(args) != 2 {
			s.ChannelMessageSendReply(m.ChannelID, "use **.jogar <usuário>**", m.Reference())
			return
		}
		s.ChannelMessageSendReply(m.ChannelID, args[1]+" joga com o menino pô", m.Reference())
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
