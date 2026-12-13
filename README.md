# clanker
the basix linux IRC bot

this is a bot that sends git notifications to our irc channel (#basixlinux on https://oftc.net/)

this is probably useful for to you if you want that in general, nothing about this is basix specific

# building

``go build -trimpath -ldflags '-s -w' .``

you can add `CGO_ENABLED=0` if you don't want a libc dependency

# configuration

everything comes from the environment, particularly:

* `IRC_SERVER` - 'host:port' of the servers TLS port
* `IRC_CHANNEL` - channel to join and announce in
* `IRC_NICK` - nickname (username)
* `WEBHOOK_SECRET` - secret from the github webhook
* `WEBHOOK_LISTEN` - address for the http server, defaults to `:3000`
* `IRC_SASL` - if set, log in with SASL and give up if it fails
* `IRC_USER` - plain SASL account name
* `IRC_PASS` - plain SASL password
* `IRC_CERT` - PEM file with a client cert and its key (for certfp)
* `IRC_BOTMODE` - if set, set the servers bot user mode (probably `+B`)
* `IRC_SHOW_ISSUES` - if set, announce issues
* `IRC_SHOW_FORKS` - if set, show forks

for networks that dont have SASL PLAIN like OFTC, register the clients certfp with NickServ and only set `IRC_CERT`

# github setup

add a webhook to a repo or org:

- payload url: `https://<blah>/webhook`
- content type: `application/json` (form-encoded works too)
- secret: the value of `WEBHOOK_SECRET`
- events: pushes, PRs, issues, forks

the bot just uses HTTP, put a reverse proxy in front of it like caddy or lighttpd or something, it will answer 401 for unsigned or incorrectly signed requests and 503 if it isnt connected to IRC so failures can be retried from githubs webhook settings

# misc

i cannot believe i actually got the username 'clanker' on oftc, pretty sick

i used https://github.com/void-linux/ircbot as a slight reference for this, but am not using the same IRC library
