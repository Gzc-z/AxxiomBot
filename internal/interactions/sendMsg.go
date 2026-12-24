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

type keyFuncs struct {
	User    func(id string) (string, error)
	Members func(GuildID int) (int, error)
}

type McRules struct {
	// discordgo essential
	s *discordgo.Session
	m *discordgo.MessageCreate

	// st... why?
	ST *discordgo.Message

	Args    []string
	LenArgs int

	Author *discordgo.User

	Ref *discordgo.MessageReference

	Guild discordgo.Guild

	// thats initial idea of generic funcs to interactions
	Opts keyFuncs
}

func GetMCRules(s *discordgo.Session, m *discordgo.MessageCreate) *McRules {
	return &McRules{
		s: s,
		m: m,
	}
}

// Send messages with interaction message
func (r McRules) Send(msg ...string) (*discordgo.Message, error) {
	message := strings.Join(msg, " ")
	return r.s.ChannelMessageSend(r.m.ChannelID, message)
}

// Reply messages with interaction message
func (r McRules) Reply(msg ...string) (*discordgo.Message, error) {
	message := strings.Join(msg, " ")
	return r.s.ChannelMessageSendReply(r.m.ChannelID, message, r.m.Reference())
}

// SendComplex messages with interaction message
func (r McRules) SendComplex(msg *discordgo.MessageSend) (*discordgo.Message, error) {
	return r.s.ChannelMessageSendComplex(r.m.ChannelID, msg)
}

// User gets user info by his id
func (r McRules) User(id string) (*discordgo.User, error) {
	return r.s.User(id)
}

// Members gets guild memebrs info
// limit: limit how many user gets
func (r McRules) Members(GuildID string, limit int) ([]*discordgo.Member, error) {
	return r.s.GuildMembers(GuildID, "", limit)
}

// i really dunno what do i do here
func format(msg ...string) string {
	return fmt.Sprint(msg)
}
