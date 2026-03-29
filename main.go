package main

import (
	"bot/warera/commands"
	"bot/warera/configs"
	"bot/warera/utils"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
)

func main() {
	config, err := configs.LoadConfig()
	if err != nil {
		log.Fatalln(err.Error())
	}

	dg, err := discordgo.New("Bot " + config.Token)
	if err != nil {
		log.Fatalf("greska pri kreiranju Discord sesije: %v", err)
	}

	// Custom Transport with optimized settings
	customTransport := &http.Transport{
		MaxIdleConns:        100,              // Max idle connections across all hosts
		MaxIdleConnsPerHost: 20,               // Max idle connections per single host (default is 2)
		IdleConnTimeout:     90 * time.Second, // Time an idle connection stays in the pool
		DisableKeepAlives:   false,            // Keep-alives enabled by default, explicit for clarity
	}

	// Create the client with the custom transport and set a total request timeout
	sharedClient := &http.Client{
		Transport: customTransport,
		Timeout:   30 * time.Second, // Total timeout for the entire request
	}

	// Za slash komande nam ne treba Message Content intent.
	// Ovo je dovoljno za jednostavan bot.
	dg.Identify.Intents = discordgo.IntentsGuilds

	dg.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Ulogovan kao %s#%s", s.State.User.Username, s.State.User.Discriminator)
	})

	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}

		data := i.ApplicationCommandData()

		switch data.Name {
		case "ping":
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Pong!",
				},
			})
			if err != nil {
				log.Printf("greska pri odgovoru na /ping: %v", err)
			}

		case "bosna":
			// odmah potvrdi interaction da ne istekne
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			})
			if err != nil {
				log.Printf("greska pri deferred odgovoru na /bosna: %v", err)
				return
			}

			msg := commands.CheckCountryBuild(sharedClient, &config)
			parts := utils.SplitMessage(msg, 2000)

			// prvi dio ide kao edit originalnog deferred odgovora
			_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: &parts[0],
			})
			if err != nil {
				log.Printf("greska pri editovanju originalnog odgovora za /bosna: %v", err)
				return
			}

			// ostali dijelovi kao follow-up poruke
			for _, part := range parts[1:] {
				_, err := s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{
					Content: part,
				})
				if err != nil {
					log.Printf("greska pri slanju followup poruke za /bosna: %v", err)
					return
				}
			}

		case "neprijatelj":
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			})
			if err != nil {
				log.Printf("greska pri deferred odgovoru na /neprijatelj: %v", err)
				return
			}

			msg := commands.CheckEnemiesBuild(sharedClient, &config)
			parts := utils.SplitMessage(msg, 2000)

			_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: &parts[0],
			})
			if err != nil {
				log.Printf("greska pri editovanju originalnog odgovora za /neprijatelj: %v", err)
				return
			}

			for _, part := range parts[1:] {
				_, err := s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{
					Content: part,
				})
				if err != nil {
					log.Printf("greska pri slanju followup poruke za /neprijatelj: %v", err)
					return
				}
			}

		case "hello":
			username := "prijatelju"
			if i.Member != nil && i.Member.User != nil {
				username = i.Member.User.Username
			} else if i.User != nil {
				username = i.User.Username
			}

			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Zdravo " + username + "!",
				},
			})
			if err != nil {
				log.Printf("greska pri odgovoru na /hello: %v", err)
			}
		}
	})

	err = dg.Open()
	if err != nil {
		log.Fatalf("greska pri konekciji na Discord: %v", err)
	}
	defer dg.Close()

	log.Println("Bot je pokrenut, registrujem slash komande...")

	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "ping",
			Description: "Odgovara sa Pong!",
		},
		{
			Name:        "hello",
			Description: "Pozdravi korisnika",
		},
		{
			Name:        "bosna",
			Description: "Drzavna statistika igraca",
		},
		{
			Name:        "neprijatelj",
			Description: "Da li je neprijatelj war/eco",
		},
	}

	var registered []*discordgo.ApplicationCommand

	for _, cmd := range commands {
		created, err := dg.ApplicationCommandCreate(config.AppId, config.GuildId, cmd)
		if err != nil {
			log.Fatalf("greska pri kreiranju komande %q: %v", cmd.Name, err)
		}
		registered = append(registered, created)
		log.Printf("registrovana komanda: /%s", created.Name)
	}

	log.Println("Sve spremno. Probaj /ping, /hello i /bosna")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop

	log.Println("Gasim bota... brisem registrovane guild komande")

	for _, cmd := range registered {
		err := dg.ApplicationCommandDelete(config.AppId, config.GuildId, cmd.ID)
		if err != nil {
			log.Printf("ne mogu obrisati komandu %q: %v", cmd.Name, err)
		}
	}
}
