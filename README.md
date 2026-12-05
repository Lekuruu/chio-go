# Chio

Chio (Bancho Input/Output) is a bancho packet serialization library written in go, that aims to support as many clients as possible.

> [!WARNING]
> This project is a work in progress and is not ready for production usage yet.
> For a full implementation, please view [chio.py](https://github.com/Lekuruu/chio.py)!

## Example Usage

```go
import (
    "io"

    "github.com/Lekuruu/chio-go"
)

// Assuming you have some kind of tcp server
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
