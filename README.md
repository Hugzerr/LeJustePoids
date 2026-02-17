# Le Juste Poids

Le jeu !

Jeux en LAN avec hôte principal (programme windows) pour afficher la partie
Rejoint par les joueurs sur mobile (webapp) pour sasir leur prédiction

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

- Separate player/host logic
- Finish player UI
- Player joining fallback (display URL, sharing option)
- UI Design
- _maybe_ Interface websocket logic with go channels as in this [guide](https://dev.to/danielkun/go-asynchronous-and-safe-real-time-broadcasting-using-channels-and-websockets-4g5d)

# Done

- Common client side for easier dev
- Game logic (player connection, launch game, rounds, reveal guesses then final scores)
- Architecture server-client (host and player) with websocket connections
