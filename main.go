// thank you https://github.com/void-linux/ircbot for the reference
package main

import (
    "crypto/tls"
    "net/http"
    "log"
    "os"
    "os/signal"
    "strings"
    "syscall"

    "github.com/ergochat/irc-go/ircevent"
    "github.com/ergochat/irc-go/ircmsg"
    "github.com/go-playground/webhooks/v6/github"
)

func main() {
    channel := os.Getenv("IRC_CHANNEL")
    bot_mode := os.Getenv("IRC_BOTMODE")
    show_forks := os.Getenv("IRC_SHOW_FORKS")
    show_issues := os.Getenv("IRC_SHOW_ISSUES")
    secret := os.Getenv("WEBHOOK_SECRET")
    if secret == "" {
        log.Fatal("WEBHOOK_SECRET is not set. Cannot continue.")
    }

    conn := &ircevent.Connection{
        Server:      os.Getenv("IRC_SERVER"),
        Nick:        os.Getenv("IRC_NICK"),
        UseTLS:      true,
        TLSConfig:   &tls.Config{},
        QuitMessage: "later nerds",
    }

    // auth config
    if certfile := os.Getenv("IRC_CERT"); certfile != "" {
        // certfp for oftc, used for sasl external if IRC_SASL is set
        cert, err := tls.LoadX509KeyPair(certfile, certfile)
        if err != nil {
            log.Fatal(err)
        }

        conn.TLSConfig.Certificates = []tls.Certificate{cert}
        conn.SASLMech = "EXTERNAL"
    }

    if _, use := os.LookupEnv("IRC_SASL"); use {
        conn.UseSASL = true
        conn.SASLLogin = os.Getenv("IRC_USER")
        conn.SASLPassword = os.Getenv("IRC_PASS")
    }

    // runs after every reconnection so the bot rejoins after a netsplit
    conn.AddConnectCallback(func(e ircmsg.Message) {
        log.Println("Connected to server")
        if mode := conn.ISupport()["BOT"]; mode != "" && bot_mode != "" {
            log.Printf("Enabling bot mode (+%s)\n", mode)
            conn.Send("MODE", conn.CurrentNick(), "+"+mode)
        }

        conn.Join(channel)
    })

    // RPL_ENDOFNAMES
    conn.AddCallback("366", func(e ircmsg.Message) {
        log.Println("Connected to channel")
    })
    if err := conn.Connect(); err != nil {
        log.Fatal(err)
    }

    // http setup for github shit
    hook, _ := github.New(github.Options.Secret(secret))
    http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request){
        payload, err := hook.Parse(r,
            github.PushEvent,
            github.PullRequestEvent,
            github.ForkEvent,
            github.IssuesEvent,
    )

    if err == github.ErrEventNotFound {
        return // github sends a ping when a hook is created
    }
    if err != nil {
        log.Println("Error parsing hook:", err)
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    switch p := payload.(type) {
    case github.IssuesPayload:
        action := actionColor(p.Action)
        if p.Repository.Private || show_issues == "" || action == "" {
            return
        }
        
        conn.Noticef(channel, "[\x0302%s\x0f] \x0307%s\x0f %s issue \x0313#%d\x0f (\x0310%s\x0f): \x0314%s\x0f",
            p.Repository.Name, p.Sender.Login, action, p.Issue.Number, p.Issue.Title, p.Issue.HTMLURL)

    case github.PullRequestPayload:
        action := actionColor(p.Action)
        if p.Repository.Private || action == "" {
            return
        }

        conn.Noticef(channel, "[\x0302%s\x0f] \x0307%s\x0f %s pull request \x0313#%d\x0f (\x0310%s\x0f): \x0314%s\x0f",
            p.Repository.Name, p.Sender.Login, action, p.Number, p.PullRequest.Title, p.PullRequest.HTMLURL)

    case github.PushPayload:
        if p.Repository.Private || p.Ref != "refs/heads/"+p.Repository.DefaultBranch {
            return
        }

        forced := ""
        if p.Forced {
            forced = "\x0304force-"
        }
        commitSfx := "s"
        if len(p.Commits) == 1 {
            commitSfx = ""
        }

        shortMsg, _, _ := strings.Cut(p.HeadCommit.Message, "\n")
        conn.Noticef(channel, "[\x0302%s\x0f] \x0307%s\x0f %spushed\x0f \x0308%d\x0f commit%s (%.8s -> %.8s, new HEAD: \x0310%s\x0f): \x0314%s\x0f",
            p.Repository.Name, p.Sender.Login, forced, len(p.Commits), commitSfx, p.Before, p.After, shortMsg, p.Compare)

        case github.ForkPayload:
            if p.Repository.Private || show_forks == "" {
                return
            }

            conn.Noticef(channel, "[\x0302%s\x0f] \x0307%s\x0f forked the repository to \x0307%s\x0f: \x0314%s\x0f",
                p.Repository.Name, p.Sender.Login, p.Forkee.FullName, p.Forkee.HTMLURL)
        }
    })

    go func() { log.Fatal(http.ListenAndServe(":3000", nil)) }()

    // shutdown
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    go func() {
        log.Println(<-sig)
        conn.Quit()
    }()

    conn.Loop() // reconnects if needed, returns once Quit finishes
    log.Println("Exiting")
}

// actionColor returns the colored verb for an issue or pr
// or "" for actions that arent announced
func actionColor(action string) string {
    switch action {
    case "opened":
        return "\x0303opened\x0f"
    case "closed":
        return "\x0305closed\x0f"
    case "reopened":
        return "\x0308reopened\x0f"
    }

    return ""
}
