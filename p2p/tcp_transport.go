package p2p

import (
	"fmt"
	"net"
	"sync"
)
type TcpTransport struct {
	ListenerAdresss string
	Listener net.Listener
	Mu  sync.RWMutex
	Peers map[net.Addr] Peer 
}
func NewTcpTransport (listenAdr string)*TcpTransport{
return &TcpTransport{
	ListenerAdresss: listenAdr,
}
}
func (t *TcpTransport)  ListenAndAccept () error{
	var err error
t.Listener ,  err  = net.Listen("tcp" , t.ListenerAdresss)
if err != nil {
return err 
}
go  t.AcceptLoop()
return nil 
}


func (t *TcpTransport) AcceptLoop () {
	var err error 
	conn , err  := t.Listener.Accept()
if err != nil {
fmt.Printf("error: %s\n", err)
}
go t.HandleConn(conn)

}

func (t * TcpTransport) HandleConn(conn net.Conn){
fmt.Println("new incomming connection " , conn )
}


