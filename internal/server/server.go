package server

import (
	"bufio"
	"errors"
	"io"
	"log"
	"mini-redis/internal/resp"
	"net"
)

type Handler func(args [][]byte) resp.Value

type Server struct {
	addr    string
	handler Handler
}

func NewServer(addr string, handler Handler) *Server {
	return &Server{
		addr:    addr,
		handler: handler,
	}
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	err = s.Serve(ln)
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}

		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		v, err := resp.ReadValue(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			log.Printf("Error read RESP Value : %v", err)
			return
		}

		args, err := extractArgs(v)
		if err != nil {
			log.Printf("Error RESP value line : %v", err)
			err = resp.WriteValue(writer, resp.Value{Type: resp.Error, Bulk: []byte("ERROR : RESP value line is Error")})
			err = writer.Flush()
			if err != nil {
				log.Printf("Error writer Flush : %v", err)
			}
			return
		}

		reply := s.handler(args)
		err = resp.WriteValue(writer, reply)
		if err != nil {
			log.Printf("Error write RESP Value : %v", err)
			return
		}
		err = writer.Flush()
		if err != nil {
			log.Printf("Error writer Flush : %v", err)
			return
		}
	}
}

func extractArgs(v resp.Value) ([][]byte, error) {
	if v.Type != resp.Array {
		return nil, errors.New("The Value is not Array")
	} else if v.IsNull {
		return nil, errors.New("Array is Null")
	} else if len(v.Array) == 0 {
		return nil, errors.New("Size of Array is 0")
	}

	args := make([][]byte, 0, len(v.Array))

	for _, elem := range v.Array {
		if elem.Type != resp.BulkString {
			return nil, errors.New("The element is not BulkString")
		} else if elem.IsNull {
			return nil, errors.New("BulkString is Null")
		}
		args = append(args, elem.Bulk)
	}

	return args, nil
}
