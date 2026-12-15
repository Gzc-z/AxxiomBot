// Package texts text commands
package texts

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"time"

	"axxiom/internal/config"
	"axxiom/internal/interactions"

	"github.com/bwmarrin/discordgo"
)

type PingMine struct {
	Online bool
	Time   time.Duration
}

func Help(rule interactions.McRules) {
	rule.Reply("## comandos disponíveis")
	rule.Send("")
	// for _, v := range interactions.Commands {
	// 	s.ChannelMessageSendComplex(m.ChannelID, ui.CommandsResponse(v))
	// }
	// txtc := fmt.Sprintf("## comandos de texto: \n")
	// for _, cmd := range BuiltInScripts {
	// 	txtc += fmt.Sprintf(".%s\n", cmd)
	// }
	// s.ChannelMessageSend(m.ChannelID, txtc)
}

func Apostar(rule interactions.McRules) {
	if rule.LenArgs != 2 {
		rule.Reply("use **apostar <aposta>**")
		return
	}

	aposta, err := strconv.ParseFloat(rule.Args[1], 32)
	if err != nil {
		rule.Reply("error: numero inválido")
		return
	}
	if aposta <= 0 {
		rule.Reply("vou ignorar isso...")
		return
	}
	if aposta >= 100_000_000 {
		rule.Reply("não apostamos essa quantia nessa mesa")
		return
	}
	r := rand.Float32()
	if r > 0.55 {
		r += 1
	}
	calc := float32(aposta) * r
	if float32(aposta) > calc {
		rule.Reply("Você apostou %v, e perdeu kkkk")
		return
	}
	rule.Reply("Você ganhou %v :)")
}

func Timer(rule interactions.McRules) {
	if rule.LenArgs != 2 {
		rule.Reply("use **timer <segundos>**")
		return
	}

	n, err := strconv.Atoi(rule.Args[1])
	if err != nil {
		rule.Reply("numero inválido\no tempo é medido em segundos")
		return
	}
	timer := time.NewTimer(time.Duration(n) * time.Second)
	<-timer.C
	rule.Reply("O tempo acabou")
}

func Members(rule interactions.McRules) {
	// for u := range rule.Args[1:len(rule.LenArgs)] {
	// }
	var count int
	members := rule.Guild.Members

	rule.Reply("## Membros:\n`")
	for _, v := range members {
		count++
		if count > 10 {
			rule.Reply("muitos membros!!")
			return
		}
		response := MembersProfile(v)
		rule.SendComplex(response)
	}
}

var catClient = &http.Client{Timeout: 5 * time.Second}

type catFact struct {
	Fact   string `json:"fact"`
	Length int    `json:"length"`
}

func CatFacts(rule interactions.McRules) {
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
	rule.Reply(fact.Fact)
}

func RandomColor(rule interactions.McRules) {
	rule.Reply(strconv.Itoa(rand.Intn(0xffffff)))
}

func Calc(rule interactions.McRules) {
	// ×÷π√∆£^✓%
	if rule.LenArgs == 1 {
		rule.Reply("use **calc <expressão>**")
		return
	}
	rule.Reply("essa ferramenta não funciona apropriadamente agora\npor favor contate Gzc_ sobre isso")
}

func Random(rule interactions.McRules) {
	if rule.LenArgs == 1 {
		r := rand.Intn(10)
		rule.Reply(fmt.Sprint(r))
		return
	}
	if rule.LenArgs != 2 {
		rule.Reply("numero inválido")
		return
	}
	num, err := strconv.ParseUint(rule.Args[1], 10, 64)
	if err != nil || num < 1 || num > ^uint64(0) {
		rule.Reply("numero fora de alcance")
		return
	}

	rule.Reply(strconv.FormatUint(num, 10))
}

func Mine(rule interactions.McRules) {
	// m := ctx.m
	// s := ctx.s
	//
	// pings := 5
	// for i := range pings {
	// 	stats := serverPing(s, m)
	// 	if !stats.Online {
	// 		// s.ChannelMessageSendReply(m.ChannelID, s, m.Reference)
	// 		s.ChannelMessageSendReply(m.ChannelID, "Online: 🔴", m.Reference())
	// 		return
	// 	}
	// 	s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
	// 		Content: fmt.Sprintf("Online: 🟢 %v seq=%d\n", stats.Time, i+1),
	// 		Flags:   discordgo.MessageFlagsEphemeral,
	// 	})
	// }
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
