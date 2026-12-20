# Chio

[![Go Version](https://img.shields.io/github/go-mod/go-version/Lekuruu/chio-go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/Lekuruu/chio-go.svg)](https://pkg.go.dev/github.com/Lekuruu/chio-go)
[![GitHub License](https://img.shields.io/github/license/Lekuruu/chio-go)](https://github.com/Lekuruu/osz2-go/blob/main/LICENSE)

Chio (Bancho Input/Output) is a bancho packet serialization library written in go, that aims to support as many clients as possible.

> [!WARNING]
> This project is a work in progress and is not ready for production usage yet.
> For a full tested implementation, please view [chio.py](https://github.com/Lekuruu/chio.py)!

## Example Usage

```go
import (
    "io"

    "github.com/Lekuruu/chio-go"
)

// Assuming you have any kind of server handling osu! client connections
// Proceed to parse the client version number on login, and proceed to use
// the chio library by passing in the appropriate io.Reader / io.Writer

func HandleConnection(stream io.ReadWriteCloser, version int, user chio.UserInfo) error {
    defer stream.Close()

    client := chio.GetClient(version)
    if err := client.WriteLoginReply(stream, user.Id()); err != nil {
        return err
    }
    if err := client.WriteUserPresence(stream, user); err != nil {
        return err
    }
    if err := client.WriteUserStats(stream, user); err != nil {
        return err
    }

    for {
        packet, err := client.ReadPacket(stream)
        if err != nil {
            return err
        }

        // do something with the packet ...
    }
}
```
