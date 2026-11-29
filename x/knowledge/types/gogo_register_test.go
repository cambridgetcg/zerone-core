package types

import (
	"bytes"
	"compress/gzip"
	"io"
	"reflect"
	"testing"

	gogoproto "github.com/cosmos/gogoproto/proto"
	protov2 "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// TestNestedMsgTypesGogoResolvable pins the tx-decode fix: cosmos-sdk's
// RejectUnknownFields resolves nested concrete message fields — including
// protobuf map entry messages — through the gogo registry, so every message
// the gov MsgUpdateParams embeds (Params, its synthetic map-entry types, and
// the concrete messages other knowledge Msgs carry) must be gogo-resolvable or
// the proposal tx fails to decode at CheckTx.
func TestNestedMsgTypesGogoResolvable(t *testing.T) {
	for _, name := range []string{
		"zerone.knowledge.v1.Params",
		"zerone.knowledge.v1.Params.MethodologyNormalizationBpsEntry",
		"zerone.knowledge.v1.ClaimStructure",
		"zerone.knowledge.v1.ClaimRelation",
		"zerone.knowledge.v1.DemandReport",
		"zerone.knowledge.v1.TokenizerSpec",
		"zerone.knowledge.v1.TraceSchema",
		"zerone.knowledge.v1.CorpusSelector",
		"zerone.knowledge.v1.ReviewAttestation",
	} {
		if gogoproto.MessageType(name) == nil {
			t.Fatalf("%s not in the gogo registry — knowledge MsgUpdateParams txs will fail to decode", name)
		}
	}
}

// TestMethodologyNormalizationBpsEntryDescriptorMatchesProto ensures the
// synthetic map-entry carrier registered for unknownproto.RejectUnknownFields
// resolves to the exact Params.MethodologyNormalizationBpsEntry descriptor
// (key: string = 1, value: uint64 = 2, map_entry = true), catching any future
// genesis.proto reordering that would shift the descriptor path.
func TestMethodologyNormalizationBpsEntryDescriptorMatchesProto(t *testing.T) {
	const name = "zerone.knowledge.v1.Params.MethodologyNormalizationBpsEntry"
	typ := gogoproto.MessageType(name)
	if typ == nil {
		t.Fatalf("%s is not registered in the gogo registry", name)
	}
	val := reflect.New(typ).Elem().Interface()
	descIface, ok := val.(interface{ Descriptor() ([]byte, []int) })
	if !ok {
		t.Fatalf("%s registered type %T does not implement Descriptor()", name, val)
	}
	gz, path := descIface.Descriptor()
	gzr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatalf("gunzip descriptor: %v", err)
	}
	raw, err := io.ReadAll(gzr)
	if err != nil {
		t.Fatalf("read descriptor: %v", err)
	}
	var fd descriptorpb.FileDescriptorProto
	if err := protov2.Unmarshal(raw, &fd); err != nil {
		t.Fatalf("unmarshal FileDescriptorProto: %v", err)
	}
	if len(path) < 2 {
		t.Fatalf("expected nested descriptor path, got %v", path)
	}
	md := fd.MessageType[path[0]]
	for _, idx := range path[1:] {
		md = md.NestedType[idx]
	}
	if md.GetName() != "MethodologyNormalizationBpsEntry" {
		t.Fatalf("descriptor resolved to %q, want MethodologyNormalizationBpsEntry", md.GetName())
	}
	if !md.GetOptions().GetMapEntry() {
		t.Fatalf("resolved descriptor %q does not have map_entry=true", md.GetName())
	}
	if len(md.Field) != 2 ||
		md.Field[0].GetName() != "key" || md.Field[0].GetNumber() != 1 || md.Field[0].GetType() != descriptorpb.FieldDescriptorProto_TYPE_STRING ||
		md.Field[1].GetName() != "value" || md.Field[1].GetNumber() != 2 || md.Field[1].GetType() != descriptorpb.FieldDescriptorProto_TYPE_UINT64 {
		t.Fatalf("unexpected map entry fields: %v", md.Field)
	}
}
