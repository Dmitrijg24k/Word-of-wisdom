package proto

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

const MaxLineBytes = 1024 * 1024

func WriteJSONLine(w io.Writer, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

func ReadJSONLine(r *bufio.Reader, v interface{}) error {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return err
	}

	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
	}

	return json.Unmarshal(line, v)
}
