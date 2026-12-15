package interactions

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

type model interface {
	send(string)
	reply(string, *discordgo.MessageReference)
}

type McRules struct {
	// discordgo essential
	s *discordgo.Session
	m *discordgo.MessageCreate

	Args    []string
	LenArgs int

	// user's message reference
	Ref *discordgo.MessageReference
}

func GetMCRules(s *discordgo.Session, m *discordgo.MessageCreate) McRules {
	return McRules{
		s: s,
		m: m,
	}
}

func (r McRules) Send(msg ...string) {
	message := strings.Join(msg, "\n")
	r.s.ChannelMessageSend(r.m.ChannelID, message)
}

func (r McRules) Reply(msg ...string) {
	message := strings.Join(msg, "\n")
	r.s.ChannelMessageSendReply(r.m.ChannelID, message, r.m.Reference())
}
