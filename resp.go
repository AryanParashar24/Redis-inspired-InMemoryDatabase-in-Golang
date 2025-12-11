package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

const (
	STRING  = '+'
	ERROR   = '-'
	INTEGER = ':'
	BULK    = '$'
	ARRAY   = '*'
)

type Value struct {
	typ   string	// type of value received
	str   string	// value for string received
	num   int	// value fo integer received
	bulk  string	// storing struct received
	array []Value	// array will  be carrying or storing all the values received from the arrays
}

type Resp struct {	
	reader *bufio.Reader
}

// Will be reading the RESP protocol
func NewResp(rd io.Reader) *Resp{ 	// will be used at a later stage to pass the buffer from connections made
	return &Resp{reader: bufio.NewReader(rd)}
}

// To read line
func (r *Resp) readLine() (line []byte, n int, err error) {
	for {
		b, err := r.reader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		n += 1
		line = append(line, b)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}

// to read integer
func (r *Resp) readInteger() (x int, n int, err error) {
	line, n, err := r.readLine()	// it is for readingLine as per the function readLine
	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)	// JUST A VARIABLE NAME because i64 is storing a 64 bits integer
	// now here strconv does parsing for the inetger form the string instead of symbols
	// 10 becasue its a base-10 number and parsing as a 64-bits signed integer
	
	if err != nil {		// we could have even replaced i64 with numberReturned
		return 0, n, err
	}
	return int(i64), n, nil	// if we would ahve replaced i64 then we could have even replaced i64 here with numberReturned
}

// creating the methods that will read from the buffer recursively so that we may read messages from buffer continously as they come
func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()

	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK:
		return r.readBulk()
	default:
		fmt.Printf("Unknown type: %v", string(_type))
		return Value{}, nil
	}
}

// 	
func (r *Resp) readArray() (Value, error) {
	v := Value{}
	v.typ = "array"

	// read length of array
	len, _, err := r.readInteger()	// to perform "for" loop with length as the last item of the array
	if err != nil {
		return v, err
	}

	// foreach line, parse and read the value
	v.array = make([]Value, 0)	// making a slice of Value type to store the array values
	for i := 0; i < len; i++ {
		val, err := r.Read()	// to recheck if its still an array or bulk string
		if err != nil {
			return v, err
		}

		// append parsed value to array
		v.array = append(v.array, val)
	}

	return v, nil
}

func (r *Resp) readBulk() (Value, error) {
	v := Value{}

	v.typ = "bulk"

	len, _, err := r.readInteger()
	if err != nil {
		return v, err
	}

	bulk := make([]byte, len)	// making a byte slice of length 'len' to read the bulk string

	r.reader.Read(bulk)

	v.bulk = string(bulk)

	// Read the trailing CRLF
	r.readLine() // Note that we call r.readLine() after reading the string to read the ‘\r\n’ that follows each bulk string. 
	// If we don’t do this, the pointer will be left at ‘\r’ and the Read method won’t be able to read the next bulk string correctly.

	return v, nil
}

// Marshal Value to bytes
func (v Value) Marshal() []byte {
	switch v.typ {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "string":
		return v.marshalString()
	case "null":
		return v.marshallNull()
	case "error":
		return v.marshallError()
	default:
		return []byte{}
	}
}

func (v Value) marshalString() []byte {	// we create a byte array and add the String, followed by the CRLF (\r\n)
	var bytes []byte	// without the CRLF, there will be a problem because the RESP client will not understand the response without it.
	bytes = append(bytes, STRING)	// lets say for OK -> ['+']
	bytes = append(bytes, v.str...)	// ['+', 'O', 'K']
	bytes = append(bytes, '\r', '\n')	// ['+', 'O', 'K', '\r', '\n']

	return bytes
}

func (v Value) marshalBulk() []byte {
	var bytes []byte
	bytes = append(bytes, BULK)	// lets say for Aryan -> ['$']
	bytes = append(bytes, strconv.Itoa(len(v.bulk))...)		// ['$','5']
	bytes = append(bytes, '\r', '\n')	// ['$','5','\r','\n']
	bytes = append(bytes, v.bulk...)	// ['$','5','\r','\n','A','r','y','a','n']
	bytes = append(bytes, '\r', '\n')	// ['$','5','\r','\n','A','r','y','a','n','\r','\n']

	return bytes
}

func (v Value) marshalArray() []byte {
	len := len(v.array)
	var bytes []byte
	bytes = append(bytes, ARRAY)	// ['*']
	bytes = append(bytes, strconv.Itoa(len)...)	// ['*','2']
	bytes = append(bytes, '\r', '\n')	// ['*','2','\r','\n']

	for i := 0; i < len; i++ {
		bytes = append(bytes, v.array[i].Marshal()...)	// appending the marshalled values of each element in the array
	}
	return bytes
}

func (v Value) marshallError() []byte {		// Null and Error in case we need to respond to the client that the data is not found or there is an error.
	var bytes []byte	
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')

	return bytes
}

func (v Value) marshallNull() []byte {
	return []byte("$-1\r\n")
}

// Writer

type Writer struct {
	writer io.Writer	// it takes writer io.Writer interface
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w}
}

func (w *Writer) Write(v Value) error {
	var bytes = v.Marshal()

	_, err := w.writer.Write(bytes)
	if err != nil {
		return err
	}

	return nil
}