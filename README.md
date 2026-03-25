# Le Juste Poids

Le jeu !

Jeux en LAN avec hôte principal (programme windows) pour afficher la partie
Rejoint par les joueurs sur mobile (webapp) pour saisir leurs prédictions

# Run (for dev)

## Tailwind

```
.\static\tailwindcss.exe -i .\static\common\input.css -o .\static\common\style.css --watch
```

## Server

```
go build; .\lejustepoids.exe
```

# TODO

- Handle wsarecv error (connection closed by remote host) as close error
- UI Design
- Add error banner
- _maybe_ Interface websocket logic with go channels as in this [guide](https://dev.to/danielkun/go-asynchronous-and-safe-real-time-broadcasting-using-channels-and-websockets-4g5d)

# Done

- Game logic (player connection, launch game, rounds, reveal guesses then final scores)
- Architecture server-client (host and player) with websocket connections
- Common client side for easier dev
- Separate player/host logic
- Player joining fallback (display URL, sharing option)
- Player in lobby (avatar selection) while waiting to re-join
- Finish player avatar selection
