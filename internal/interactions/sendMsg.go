package interactions

import (
	"fmt"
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

	// st... why?
	ST *discordgo.Message

	Args    []string
	LenArgs int

	// user's message reference
	Ref *discordgo.MessageReference

	Guild discordgo.Guild
}

func GetMCRules(s *discordgo.Session, m *discordgo.MessageCreate) McRules {
	return McRules{
		s: s,
		m: m,
	}
}

func format(msg string, verbs ...any) string {
	return fmt.Sprintf(msg, verbs...)
}

func (r McRules) Send(msg ...string) (*discordgo.Message, error) {
	message := strings.Join(msg, " ")
	if len(msg) > 1 {
		message = format(msg[0], msg[1:])
	} else if len(msg) < 1 {
		r.s.ChannelMessageSend(r.m.ChannelID, "\n")
	}

	return r.s.ChannelMessageSend(r.m.ChannelID, message)
}

func (r McRules) Reply(msg ...string) (*discordgo.Message, error) {
	message := strings.Join(msg, " ")
	if len(msg) > 1 {
		message = format(msg[0], msg[1:])
	} else if len(msg) < 1 {
		r.s.ChannelMessageSendReply(r.m.ChannelID, "\n", r.m.Reference())
	}
	return r.s.ChannelMessageSendReply(r.m.ChannelID, message, r.m.Reference())
}

func (r McRules) SendComplex(msg *discordgo.MessageSend) (*discordgo.Message, error) {
	return r.s.ChannelMessageSendComplex(r.m.ChannelID, msg)
}
