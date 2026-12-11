// Package texts text commands
package texts

import (
	"axxiom/internal/config"
	"axxiom/internal/interactions"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/expr-lang/expr"
)

func Help() {
	s := ctx.s
	m := ctx.m
	s.ChannelMessageSendReply(m.ChannelID, "## commands available: ", m.Reference())
	for _, v := range interactions.Commands {
		s.ChannelMessageSendComplex(m.ChannelID, ui.CommandsResponse(v))
	}
	// txtc := fmt.Sprintf("## comandos de texto: \n")
	// for _, cmd := range BuiltInScripts {
	// 	txtc += fmt.Sprintf(".%s\n", cmd)
	// }
	// s.ChannelMessageSend(m.ChannelID, txtc)
}

func Apostar(ctx *Order) {
	s := ctx.s
	m := ctx.m
	args := ctx.args

	if len(args) != 2 {
		s.ChannelMessageSendReply(m.ChannelID, "use **apostar <aposta>**", m.Reference())
		return
	}
	aposta := args[1]
	apost, err := strconv.ParseFloat(aposta, 32)
	if apost <= 0 {
		s.ChannelMessageSendReply(m.ChannelID, "error: aposta inválida", m.Reference())
		return
	}
	r := rand.Float32()
	if r > 0.58 {
		r += 1
	}
	if err != nil {
		s.ChannelMessageSendReply(m.ChannelID, "error: numero inválido", m.Reference())
		return
	}
	calc := float32(apost) * r
	if float32(apost) > calc {
		s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("Você apostou %v, e perdeu kkkk", apost), m.Reference())
		return
	}
	s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("Você apostou %v, e ganhou %.2f", apost, calc), m.Reference())
}

func (r rules) Timer() {

	if len(r.Args) != 2 {
		s.ChannelMessageSendReply(m.ChannelID, "error: use **timer <segundos>**", m.Reference())
		return
	}

	n, err := strconv.Atoi(args[1])
	if err != nil {
		s.ChannelMessageSendReply(m.ChannelID, "error: numero inválido\no tempo é medido em segundos", m.Reference())
		return
	}
	s.ChannelTyping(m.ChannelID)
	timer := time.NewTimer(time.Duration(n) * time.Second)
	<-timer.C
	s.ChannelMessageSendReply(m.ChannelID, "O tempo acabou", m.Reference())
}

func Members(ctx *Order) {
	members, _ := ctx.s.GuildMembers(ctx.m.GuildID, "", 100)
	ctx.s.ChannelMessageSendReply(ctx.m.ChannelID, "## Membros:\n`", ctx.m.Reference())
	if len(members) > 10 {
		return
	}
	for _, v := range members {
		response := ui.MembersProfile(v)
		ctx.s.ChannelMessageSendComplex(ctx.m.ChannelID, response)
	}
}

var catClient = &http.Client{Timeout: 5 * time.Second}

type catFact struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}

func CatFacts(ctx *Order) {
	r, err := http.Get("https://catfact.ninja/fact")
	if err != nil {
		log.Println("catfact request: ", err)
		return
	}
	defer r.Body.Close()

	if r.StatusCode != http.StatusOK {
		log.Printf("catfact: unexpected status %d", r.StatusCode)
		return
	}

	var fact catFact
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&fact); err != nil {
		log.Println("catfact decode: ", err)
		return
	}
	ctx.s.ChannelMessageSendReply(ctx.m.ChannelID, fact.Fact, ctx.m.Reference())
}

func RandomColor(ctx *Order) {
	ctx.s.ChannelMessageSendReply(ctx.m.ChannelID, strconv.Itoa(rand.Intn(0xffffff)), ctx.m.Reference())
}

func Calc(ctx *Order) {
	// ×÷π√∆£^✓%
	m := ctx.m
	if len(ctx.args) == 1 {
		ctx.s.ChannelMessageSendReply(m.ChannelID, "use **calc <expressão>**", m.Reference())
		return
	}
	expression := strings.Join(ctx.args[1:], " ")
	expression = strings.ReplaceAll(expression, "×", "*")
	expression = strings.ReplaceAll(expression, "÷", "/")
	if len(expression) > 100 {
		fmt.Println("expression too long")
		ctx.s.ChannelMessageSendReply(m.ChannelID, "error: calculo muuuito grande\n", m.Reference())
		return
	}

	comp, err := expr.Compile(expression)
	if err != nil {
		fmt.Println(err)
		ctx.s.ChannelMessageSendReply(m.ChannelID, "error: calculo não suportado e/ou inválido (ainda)\n", m.Reference())
		return
	}

	result, err := expr.Run(comp, nil)
	if err != nil {
		fmt.Println(err)
		ctx.s.ChannelMessageSendReply(m.ChannelID, "error: expressão matemática inválida", m.Reference())
		return
	}
	ctx.s.ChannelMessageSendReply(m.ChannelID, fmt.Sprint(result), m.Reference())
}

func Random(ctx *Order) {
	args := ctx.args
	m := ctx.m
	s := ctx.s
	if len(args) == 1 {
		r := rand.Intn(10)
		s.ChannelMessageSendReply(m.ChannelID, fmt.Sprint(r), m.Reference())
		return
	}
	if len(args) != 2 {
		s.ChannelMessageSendReply(m.ChannelID, "numero inválido", m.Reference())
		return
	}
	num, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil || num < 1 || num > ^uint64(0) {
		s.ChannelMessageSendReply(m.ChannelID, "numero fora de alcance", m.Reference())
		return
	}

	r := r2.Uint64N(num)
	s.ChannelMessageSendReply(m.ChannelID, fmt.Sprint(r), m.Reference())
}

func Mine(ctx *Order) {
	m := ctx.m
	s := ctx.s

	pings := 5
	for i := range pings {
		stats := serverPing(s, m)
		if !stats.Online {
			// s.ChannelMessageSendReply(m.ChannelID, s, m.Reference)
			s.ChannelMessageSendReply(m.ChannelID, "Online: 🔴", m.Reference())
			return
		}
		s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
			Content: fmt.Sprintf("Online: 🟢 %v seq=%d\n", stats.Time, i+1),
			Flags:   discordgo.MessageFlagsEphemeral,
		})
	}
}

func serverPing(s *discordgo.Session, m *discordgo.MessageCreate) PingMine {
	server := config.MinecraftAddress()
	start := time.Now()

	conn, err := net.DialTimeout("tcp", server, time.Second*5)
	if err != nil {
		log.Println(err)
		return PingMine{}
	}
	defer conn.Close()

	p := PingMine{
		Online: true,
		Time:   time.Since(start),
	}
	return p
}
