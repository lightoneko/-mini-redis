package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strconv"
)

const MaxBulkSize int64 = 64 * 1024 * 1024
const MaxArrayLen int64 = 1024 * 1024

const SimpleString byte = '+'
const Error byte = '-'
const Integer byte = ':'
const BulkString byte = '$'
const Array byte = '*'

type Value struct {
	Type   byte
	Bulk   []byte
	Int    int64
	Array  []Value
	IsNull bool
}

func ReadValue(r *bufio.Reader) (Value, error) {
	var value Value

	first, err := r.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch first {
	case Array:
		value, err := getArrayRESP(r)
		if err != nil {
			return Value{}, err
		}

		return value, nil
	case BulkString:
		value.Type = BulkString
		value.IsNull = true
		line, err := readLine(r)
		if err != nil {
			return Value{}, err
		}

		pInt, err := strconv.ParseInt(string(line), 10, 64)
		if err != nil {
			return Value{}, err
		}

		if pInt == -1 {
			return value, nil
		}
		value.IsNull = false
		if pInt < -1 {
			return Value{}, errors.New("invalid resp line")
		}

		value.Int = pInt

		if value.Int+2 > MaxBulkSize {
			return Value{}, errors.New("Bulk size too large")
		}

		line, err = readNbytes(r, value.Int+2)
		if err != nil {
			return Value{}, err
		}

		if len(line) >= 2 && line[len(line)-2] == '\r' && line[len(line)-1] == '\n' {
			value.Bulk = line[:len(line)-2]
			return value, nil
		}

		return Value{}, errors.New("invalid resp line")

	case Error:
		value.Type = Error
		value.IsNull = false
		line, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		if bytes.IndexByte(line, '\r') != -1 {
			return Value{}, errors.New("invalid resp line")
		}

		value.Bulk = line

		return value, nil
	case Integer:
		value.Type = Integer
		value.IsNull = false
		line, err := readLine(r)
		if err != nil {
			return Value{}, err
		}

		pInt, err := strconv.ParseInt(string(line), 10, 64)
		if err != nil {
			return Value{}, err
		}
		value.Int = pInt

		return value, nil
	case SimpleString:
		value.Type = SimpleString
		value.IsNull = false
		line, err := readLine(r)
		if err != nil {
			return Value{}, err
		}
		if bytes.IndexByte(line, '\r') != -1 {
			return Value{}, errors.New("invalid resp line")
		}

		value.Bulk = line

		return value, nil
	default:
		return Value{}, errors.New("invalid resp type")
	}
}

func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}

	if len(line) >= 2 && line[len(line)-2] == '\r' {
		return line[:len(line)-2], nil
	}

	return nil, errors.New("invalid resp line")
}

func readNbytes(r *bufio.Reader, count int64) ([]byte, error) {
	if count < 0 || count > MaxBulkSize {
		return nil, errors.New("Bulk size too large")
	}

	nextLine := make([]byte, count)

	cnt, err := io.ReadFull(r, nextLine)
	if errors.Is(err, io.EOF) {
		return nil, io.ErrUnexpectedEOF
	}
	if err != nil || int64(cnt) != count {
		return nil, err
	}

	return nextLine, nil
}

func getArrayRESP(r *bufio.Reader) (Value, error) {
	var value Value
	value.Type = Array
	value.IsNull = true

	line, err := readLine(r)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return Value{}, io.ErrUnexpectedEOF
		}
		return Value{}, err
	}

	pInt, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return Value{}, err
	}

	if pInt == -1 {
		return value, nil
	}
	value.IsNull = false
	if pInt < -1 {
		return Value{}, errors.New("invalid resp line")
	}
	value.Int = pInt

	if value.Int > MaxArrayLen {
		return Value{}, errors.New("Array too large")
	}

	elems := make([]Value, value.Int)
	value.Array = elems

	var i int64 = 0
	for ; i < value.Int; i++ {
		value.Array[i], err = ReadValue(r)
		if errors.Is(err, io.EOF) {
			return Value{}, io.ErrUnexpectedEOF
		}
		if err != nil {
			return Value{}, err
		}
	}

	return value, nil
}
