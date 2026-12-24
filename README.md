# naganbot
Shoot yourself in Russian roulette

## Set up
### Requirements
- Docker, docker-compose
- PostgreSQL 18 or MySQL 8/MariaDB 11

### Configuration
Copy an instance of the environment file and save it as a file `.env`
```shell
cp .env.dist .env
```
... and configure as you need. Environment variables are described in comments

Build or pull docker images of application
```shell
make container-build
```
```shell
make container-pull
```

## Game modes

Chat admins choose the mode with `/ngsettings`. The new mode is used from the next game.

- Fixed (default): the game starts when the needed number of players has joined.
- Countdown: the game starts by itself. When 3 players have joined, a timer starts, and every new join resets it. The timer is 60 minutes for 3 players, 30 for 4, and 15 for 5 or more. The game never waits past midnight, and it starts at once when 10 players have joined.

A fixed lobby waits until it is full, however long it takes. A countdown lobby with a single player waits for the second one as long as it takes; with two players it lasts until midnight, and then the next `/ngjoin` starts a new game.

## Year recap

The bot sends each chat an album of pictures about the year: how many games were played, the busiest month, the bloodiest weekday and the winners of each nomination.

The album comes right after a game on 31 December. If there was no game that day, it comes after the first game in January. If a lobby from the old year is still open and its game is played after January, the album comes after that game.

Chats with fewer than 10 games or 3 players in the year get one consolation picture. Chats with no games get nothing.

If sending fails, the bot usually tries again after a later game. It does not retry when the album may have already arrived.

## Randomness & Verification

The bot uses [drand](https://drand.love) as its source of randomness — a decentralized, publicly verifiable random beacon operated by Cloudflare, Protocol Labs, and others.

### How it works

1. When a game is played, the bot fetches the latest beacon from drand's **quicknet** network (rounds every 3 seconds)
2. The beacon returns a cryptographically signed `randomness` value
3. The bot computes `SHA-256(randomness + game_id)` and uses the result to determine the outcome:
   - Bytes `[0:4]` → `% 100` → bullet type (< 3 = atomic, otherwise lead)
   - Bytes `[4:12]` → `% N` → victim index (ignored for atomic bullet — everyone dies)
4. A proof link is stored with the game and can be viewed via `/ngjoined`

### Verification

After a game is played, `/ngjoined` includes a link to the drand beacon used. To manually verify:

1. Open the proof link — note the `randomness` hex value and the `game[id]` query parameter
2. Decode `randomness` from hex to bytes
3. Compute `SHA-256(randomness_bytes + game_id_string)`
4. First 4 bytes of hash as big-endian uint32 `% 100` → bullet type
5. Bytes `[4:12]` of hash as big-endian uint64 `% N` (number of players) → victim index

The randomness is generated independently by the drand network before the game requests it — the bot cannot influence the outcome.

### Launch
Run the application using the Make tool
```shell
make start
```
