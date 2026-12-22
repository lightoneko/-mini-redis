package server

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"mini-redis/internal/resp"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type Handler func(args [][]byte) resp.Value

type Server struct {
	addr        string
	handler     Handler
	IdleTimeout time.Duration //temp upper
	isClosed    atomic.Bool
	conns       map[net.Conn]struct{}
	mu          sync.Mutex
	ln          net.Listener
	wg          sync.WaitGroup
}

var ErrServerClosed error = errors.New("server closed")

func NewServer(addr string, handler Handler) *Server {
	return &Server{
		addr:    addr,
		handler: handler,
		conns:   make(map[net.Conn]struct{}),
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
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		if s.isClosed.Load() {
			return ErrServerClosed
		}

		s.ln = ln
		return nil
	}()

	if err != nil {
		return err
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			if s.isClosed.Load() {
				return ErrServerClosed
			}
			return err
		}

		err = func() error {
			s.mu.Lock()
			defer s.mu.Unlock()

			if s.isClosed.Load() {
				_ = conn.Close()
				return ErrServerClosed
			}

			s.conns[conn] = struct{}{}
			s.wg.Add(1)
			go s.handleConn(conn)
			return nil
		}()

		if err != nil {
			return err
		}
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer s.wg.Done()

	defer conn.Close()

	defer func() {
		s.mu.Lock()

		delete(s.conns, conn)

		s.mu.Unlock()
	}()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	defer writer.Flush()

	countFlush := 0

	argsBuf := make([][]byte, 0, 8)

	for {
		if s.isClosed.Load() {
			return
		}

		if s.IdleTimeout > 0 && (reader.Buffered() == 0 || countFlush == 0) {
			conn.SetReadDeadline(time.Now().Add(s.IdleTimeout))
		}
		v, err := resp.ReadValue(reader)
		if err != nil {
			var newErr net.Error
			if errors.As(err, &newErr) && newErr.Timeout() {
				log.Printf("Error conn timeout : %v", err)
				return
			}
			if errors.Is(err, io.EOF) {
				return
			}
			log.Printf("Error read RESP Value : %v", err)
			return
		}

		args, err := extractArgs(v, argsBuf)
		if err != nil {
			log.Printf("Error RESP value line : %v", err)
			err = resp.WriteValue(writer, resp.Value{Type: resp.Error, Bulk: []byte("ERR protocol error: RESP value line is Error")})
			if err != nil {
				log.Printf("Error write RESP Value : %v", err)
				return
			}

			countFlush++
			if reader.Buffered() == 0 || countFlush >= 128 {
				err = writer.Flush()
				if err != nil {
					log.Printf("Error writer Flush : %v", err)
				}
				countFlush = 0
			}
			return
		}

		reply := s.handler(args)

		argsBuf = args
		clear(args)
		if cap(argsBuf) > 64 {
			argsBuf = make([][]byte, 0, 8)
		}

		err = resp.WriteValue(writer, reply)
		if err != nil {
			log.Printf("Error write RESP Value : %v", err)
			return
		}
		countFlush++

		if reader.Buffered() == 0 || countFlush >= 128 {
			err = writer.Flush()
			if err != nil {
				log.Printf("Error writer Flush : %v", err)
				return
			}
			countFlush = 0
		}
	}
}

func extractArgs(v resp.Value, dst [][]byte) ([][]byte, error) {
	if v.Type != resp.Array {
		return nil, errors.New("The Value is not Array")
	} else if v.IsNull {
		return nil, errors.New("Array is Null")
	} else if len(v.Array) == 0 {
		return nil, errors.New("Size of Array is 0")
	}

	args := dst[:0]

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

func (s *Server) Shutdown(ctx context.Context) error {
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		s.isClosed.Store(true)

		if s.ln != nil {
			err := s.ln.Close()
			if err != nil {
				log.Printf("Error close listener : %v", err)
				return err
			}
			s.ln = nil
		}

		for conn := range s.conns {
			conn.SetReadDeadline(time.Now())
		}

		return nil
	}()

	if err != nil {
		return err
	}

	fin := make(chan int, 1)

	go func() {
		s.wg.Wait()
		fin <- 1
	}()

	select {
	case <-fin:
		{
			return nil
		}

	case <-ctx.Done():
		{
			func() {
				s.mu.Lock()
				defer s.mu.Unlock()

				for conn := range s.conns {
					conn.Close()
				}
			}()

			return ctx.Err()
		}
	}
}
