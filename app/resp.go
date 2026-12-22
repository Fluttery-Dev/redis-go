package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

const (
	STRING  byte = '+'
	ERROR   byte = '-'
	INTEGER byte = ':'
	BULK    byte = '$'
	ARRAY   byte = '*'
)

type value struct {
	Type   byte
	Num    int64
	Str    string
	Bulk   string
	Array  []value
	IsNull bool
}

type Resp struct {
	reader *bufio.Reader
}

func NewResp(rd io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(rd)}
}

func (r *Resp) Read() (value, error) {

	_type, err := r.reader.ReadByte()

	if err != nil {
		return value{}, err
	}

	switch _type {

	// case STRING:
	case BULK:
		return r.ReadBulk()
	case ARRAY:
		return r.ReadArray()
	// case INTEGER:
	// case ERROR:
	default:
		fmt.Printf("Unknown type: %v", string(_type))
		return value{}, nil
	}

}

func (r *Resp) ReadLine() (line []byte, err error) {

	n := 0

	for {
		ch, err := r.reader.ReadByte()
		if err != nil {
			return nil, err
		}
		n += 1
		line = append(line, ch)

		if n >= 2 && line[n-2] == '\r' && line[n-1] == '\n' {
			return line[:n-2], nil
		}
	}
}

func (r *Resp) ReadInt() (num int64, err error) {

	line, err := r.ReadLine()

	if err != nil {
		return 0, err
	}

	num, err = strconv.ParseInt(string(line), 10, 64)

	if err != nil {
		return 0, err
	}

	return num, nil
}

func (r *Resp) ReadBulk() (val value, err error) {
	val.Type = BULK

	n, err := r.ReadInt()
	if err != nil {
		return val, err
	}

	if n == -1 {
		val.IsNull = true
		return val, nil
	}

	if n < (-1) || n > (512*1024*1024) {
		return value{}, errors.New("ERR Protocol error: invalid bulk length")
	}

	bulk := make([]byte, n)

	_, err = io.ReadFull(r.reader, bulk)
	if err != nil {
		return val, err
	}

	val.Bulk = string(bulk)
	_, err = r.ReadLine()
	if err != nil {
		return val, err
	}
	return val, nil
}

func (r *Resp) ReadArray() (val value, err error) {

	val.Type = ARRAY

	n, err := r.ReadInt()
	if err != nil {
		return val, err
	}

	if n == -1 {
		val.IsNull = true
		return val, nil
	}

	if n < (-1) || n > (512*1024*1024) {
		return value{}, errors.New("ERR Protocol error: invalid multibulk length")
	}

	val.Array = make([]value, n)

	for i := int64(0); i < n; i++ {
		v, err := r.Read()

		if err != nil {
			return val, err
		}

		val.Array[i] = v
	}

	return val, nil
}

//////////// methods for value object

func (v *value) Marshall() (bytes []byte) {

	switch v.Type {
	case STRING:
		return v.MarshallString()
	case ERROR:
		return v.MarshallError()
	case ARRAY:
		return v.MarshallArray()
	case BULK:
		return v.MarshallBulk()
	default:
		return []byte{}
	}
}

func (v *value) MarshallString() (bytes []byte) {
	bytes = append(bytes, STRING)
	bytes = append(bytes, v.Str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v *value) MarshallError() (bytes []byte) {
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.Str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v *value) MarshallBulk() (bytes []byte) {
	bytes = append(bytes, BULK)

	if !v.IsNull {
		bytes = append(bytes, strconv.Itoa(len(v.Bulk))...)
		bytes = append(bytes, '\r', '\n')
	} else {
		bytes = append(bytes, "-1"...)
		bytes = append(bytes, '\r', '\n')
		return
	}

	bytes = append(bytes, v.Bulk...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v *value) MarshallArray() (bytes []byte) {

	bytes = append(bytes, ARRAY)
	if !v.IsNull {
		bytes = append(bytes, strconv.Itoa(len(v.Array))...)
		bytes = append(bytes, '\r', '\n')
	} else {
		bytes = append(bytes, "-1"...)
		bytes = append(bytes, '\r', '\n')
		return
	}

	for _, val := range v.Array {
		bytes = append(bytes, val.Marshall()...)
	}

	return bytes

}

// func (v *value) MarshallNull() (bytes []byte) {
// 	return []byte("$-1\r\n")
// }

//////// writer

type RespWriter struct {
	writer *bufio.Writer
}

func NewRespWriter(wrt io.Writer) *RespWriter {
	return &RespWriter{writer: bufio.NewWriter(wrt)}
}

func (w *RespWriter) Write(val value) error {
	_, err := w.writer.Write(val.Marshall())

	if err != nil {
		return err
	}
	w.writer.Flush()
	return nil
}
