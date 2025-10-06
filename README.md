**Суть**: Основная цепочка - от сырых байтов через TCP до HTTP.

**Конкретные пакеты**:

- `net` - https://pkg.go.dev/net - TCP/UDP соединения, Listener, Conn, Dial
- `bufio` - https://pkg.go.dev/bufio - буферизованное чтение/запись (Reader, Writer, Scanner)
- `io` - https://pkg.go.dev/io - базовые интерфейсы Reader/Writer, Copy, ReadFull
- `bytes` - https://pkg.go.dev/bytes - работа с байтовыми слайсами, Buffer
- `net/http` - https://pkg.go.dev/net/http - HTTP клиент/сервер (построен поверх net)

**Типичный стек слоёв**:
1. `net.Conn` (сырой TCP)
2. `bufio.Reader/Writer` (буферизация поверх Conn)
3. `net/http` (парсинг HTTP поверх bufio)

Начинай с `net.Listen` → `conn.Read/Write` → потом обвязывай `bufio.NewReader(conn)`. HTTP уже использует всё это внутри, можешь подсмотреть как в `net/http/server.go`.