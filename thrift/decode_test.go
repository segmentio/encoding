package thrift_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/segmentio/encoding/thrift"
)

func TestDecodeEOF(t *testing.T) {
	p := thrift.CompactProtocol{}
	d := thrift.NewDecoder(p.NewReader(bytes.NewReader(nil)))
	v := struct{ Name string }{}

	if err := d.Decode(&v); err != io.EOF {
		t.Errorf("unexpected error returned: %v", err)
	}
}

func TestDecodeSparseFieldIDsAndRequiredBitset(t *testing.T) {
	protocols := []struct {
		name string
		p    thrift.Protocol
	}{
		{name: "binary", p: &thrift.BinaryProtocol{}},
		{name: "compact", p: &thrift.CompactProtocol{}},
	}

	t.Run("sparse field IDs spanning >= 64 decode without panic", func(t *testing.T) {
		type sparseStruct struct {
			First int32  `thrift:"1"`
			Far   string `thrift:"100"`
		}
		want := sparseStruct{First: 7, Far: "ok"}

		for _, proto := range protocols {
			t.Run(proto.name, func(t *testing.T) {
				b, err := thrift.Marshal(proto.p, &want)
				if err != nil {
					t.Fatalf("Marshal failed: %v", err)
				}
				var got sparseStruct
				if err := thrift.Unmarshal(proto.p, b, &got); err != nil {
					t.Fatalf("Unmarshal failed: %v", err)
				}
				if got != want {
					t.Errorf("got %+v, want %+v", got, want)
				}
			})
		}
	})

	t.Run("sparse required field at ID >= 65 is enforced", func(t *testing.T) {
		type sparseRequired struct {
			First int32  `thrift:"1"`
			Far   string `thrift:"100,required"`
		}
		type partial struct {
			First int32 `thrift:"1"`
		}

		for _, proto := range protocols {
			t.Run(proto.name, func(t *testing.T) {
				b, err := thrift.Marshal(proto.p, &partial{First: 1})
				if err != nil {
					t.Fatalf("Marshal failed: %v", err)
				}
				var got sparseRequired
				err = thrift.Unmarshal(proto.p, b, &got)
				var missing *thrift.MissingField
				if !errors.As(err, &missing) {
					t.Fatalf("expected *thrift.MissingField, got %v", err)
				}
				if missing.Field.ID != 100 || missing.Field.Type != thrift.BINARY {
					t.Errorf("got missing field %v, want ID=100 Type=BINARY", missing.Field)
				}
			})
		}
	})

	t.Run("missing required field after present optional field or ID gap reports the missing field", func(t *testing.T) {
		type withOptionalAndGap struct {
			Opt string `thrift:"1"`
			Req int32  `thrift:"4,required"`
		}
		type onlyOpt struct {
			Opt string `thrift:"1"`
		}

		for _, proto := range protocols {
			t.Run(proto.name, func(t *testing.T) {
				b, err := thrift.Marshal(proto.p, &onlyOpt{Opt: "present"})
				if err != nil {
					t.Fatalf("Marshal failed: %v", err)
				}
				var got withOptionalAndGap
				err = thrift.Unmarshal(proto.p, b, &got)
				var missing *thrift.MissingField
				if !errors.As(err, &missing) {
					t.Fatalf("expected *thrift.MissingField, got %v", err)
				}
				if missing.Field.ID != 4 || missing.Field.Type != thrift.I32 {
					t.Errorf("got missing field %v, want ID=4 Type=I32", missing.Field)
				}
			})
		}
	})
}
