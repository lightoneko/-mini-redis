package command

import (
	"mini-redis/internal/resp"
	"mini-redis/internal/store"
	"strings"
)

var okBytes = []byte("OK")
var pongBytes = []byte("PONG")

type CmdFunc func(args [][]byte) resp.Value

type Router struct {
	s     store.Store
	table map[string]CmdFunc
}

func (r *Router) PING(args [][]byte) resp.Value {
	if len(args) == 0 {
		return resp.Value{Type: resp.SimpleString, Bulk: pongBytes}
	} else if len(args) == 1 {
		return resp.Value{Type: resp.BulkString, Bulk: args[0]}
	} else {
		return wrongArgsErr("PING")
	}
}

func (r *Router) ECHO(args [][]byte) resp.Value {
	if len(args) == 1 {
		return resp.Value{Type: resp.BulkString, Bulk: args[0]}
	} else {
		return wrongArgsErr("ECHO")
	}
}

func (r *Router) GET(args [][]byte) resp.Value {
	if len(args) != 1 {
		return wrongArgsErr("GET")
	}

	item, ok := r.s.Get(string(args[0]))
	if !ok {
		return resp.Value{Type: resp.BulkString, IsNull: true}
	}

	return resp.Value{Type: resp.BulkString, Bulk: item}
}

func (r *Router) SET(args [][]byte) resp.Value {
	if len(args) < 2 {
		return wrongArgsErr("SET")
	}
	if len(args) > 2 {
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR syntax error")}
	}

	r.s.Set(string(args[0]), args[1])

	return resp.Value{Type: resp.SimpleString, Bulk: okBytes}
}

func (r *Router) DEL(args [][]byte) resp.Value {
	if len(args) <= 0 {
		return wrongArgsErr("DEL")
	}

	dst := bytesSliceToStrings(args)

	count := r.s.Del(dst)

	return resp.Value{Type: resp.Integer, Int: count}
}

func (r *Router) EXISTS(args [][]byte) resp.Value {
	if len(args) <= 0 {
		return wrongArgsErr("EXISTS")
	}

	dst := bytesSliceToStrings(args)

	count := r.s.Exists(dst)

	return resp.Value{Type: resp.Integer, Int: count}
}

func (r *Router) COMMAND(args [][]byte) resp.Value {
	return resp.Value{Type: resp.Array}
}

func (r *Router) CLIENT(args [][]byte) resp.Value {
	return resp.Value{Type: resp.SimpleString, Bulk: okBytes}
}

func (r *Router) CONFIG(args [][]byte) resp.Value {
	return resp.Value{Type: resp.Array}
}

func NewRouter(s store.Store) *Router {
	r := Router{
		s:     s,
		table: make(map[string]CmdFunc),
	}
	r.register()

	return &r
}

func (r *Router) register() {
	r.table["PING"] = r.PING
	r.table["ECHO"] = r.ECHO
	r.table["GET"] = r.GET
	r.table["SET"] = r.SET
	r.table["DEL"] = r.DEL
	r.table["EXISTS"] = r.EXISTS
	r.table["COMMAND"] = r.COMMAND
	r.table["CLIENT"] = r.CLIENT
	r.table["CONFIG"] = r.CONFIG
}

func (r *Router) Execute(args [][]byte) resp.Value {
	if len(args) == 0 {
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR empty command")}
	}

	cmd := strings.ToUpper(string(args[0]))

	fn, ok := r.table[cmd]
	if !ok {
		return unknownCmdErr(args)
	}

	return fn(args[1:])
}

func bytesSliceToStrings(src [][]byte) []string {
	dst := make([]string, len(src))
	for i, b := range src {
		dst[i] = string(b)
	}
	return dst
}

func wrongArgsErr(cmd string) resp.Value {
	return resp.Value{Type: resp.Error, Bulk: []byte("ERR wrong number of arguments for '" + strings.ToLower(cmd) + "' command")}
}

func unknownCmdErr(args [][]byte) resp.Value {
	strErr := "ERR unknown command '" + string(args[0]) + "', with args beginning with: "
	for i := 1; i < len(args); i++ {
		strErr = strErr + "'" + string(args[i]) + "' "
	}

	return resp.Value{Type: resp.Error, Bulk: []byte(strErr)}
}
