package uuidutil

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs()
}

// Field represents a decoded UUID field.
type Field struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Decode extracts human-readable fields from a UUID.
func Decode(id uuid.UUID) []Field {
	constrain.Ensures(func(fields []Field) bool { return len(fields) == 0 || len(fields) == 5 || len(fields) == 7 })
	if id == uuid.Nil {
		return nil
	}

	var i big.Int
	i.SetBytes(id[:])

	fields := []Field{
		{Name: "Standard String Format", Value: id.String()},
		{Name: "Single Integer Value", Value: i.String()},
		{Name: "Version", Value: fmt.Sprintf("%d", id.Version())},
		{Name: "Variant", Value: mapVariant(id.Variant())},
	}

	switch id.Version() {
	case uuid.Version(1):
		timestamp := id.Time()
		sec, nsec := timestamp.UnixTime()
		timeStamp := time.Unix(sec, nsec)
		node := id.NodeID()
		clockSeq := id.ClockSequence()

		return append(fields,
			Field{Name: "Contents - Time", Value: timeStamp.UTC().Format("2006-01-02 15:04:05.999999999 UTC")},
			Field{Name: "Contents - Clock", Value: strconv.Itoa(clockSeq)},
			Field{Name: "Contents - Node", Value: colonHex("% x", node)},
		)
	default:
		return append(fields, Field{Name: "Contents", Value: colonHex("% X", id[:])})
	}
}

// FieldsToRows converts decoded fields into table rows.
func FieldsToRows(fields []Field) [][]string {
	constrain.Ensures(func(rows [][]string) bool { return len(rows) == len(fields) })
	constrain.NoPanic()
	constrain.Terminates()
	rows := make([][]string, len(fields))
	for i, field := range fields {
		rows[i] = []string{field.Name, field.Value}
	}
	return rows
}

// Generate creates a UUID for the requested version.
func Generate(version int, namespace string) (uuid.UUID, error) {
	constrain.Needs(constrain.Clock, constrain.Random, constrain.Net, constrain.Proc)
	constrain.Ensures(func(_ uuid.UUID, err error) bool { return (1 <= version && version <= 7) || err != nil })
	constrain.Ensures(func(_ uuid.UUID, err error) bool { return (version != 3 && version != 5) || err == nil })
	switch version {
	case 1:
		return uuid.NewUUID()
	case 2:
		return uuid.NewDCEGroup()
	case 3:
		return uuid.NewMD5(uuid.NameSpaceURL, []byte(namespace)), nil
	case 4:
		return uuid.NewRandom()
	case 5:
		return uuid.NewSHA1(uuid.NameSpaceURL, []byte(namespace)), nil
	case 6:
		return uuid.NewV6()
	case 7:
		return uuid.NewV7()
	default:
		return uuid.Nil, fmt.Errorf("unsupported uuid version: %d", version)
	}
}

// colonHex prints b as colon-separated hex byte pairs; format is "% x" or "% X".
func colonHex(format string, b []byte) string {
	return strings.ReplaceAll(fmt.Sprintf(format, b), " ", ":")
}

func mapVariant(v uuid.Variant) string {
	switch v {
	case uuid.Invalid:
		return "Invalid UUID"
	case uuid.RFC4122:
		return "DCE 1.1, ISO/IEC 11578:1996"
	case uuid.Reserved:
		return "Reserved (NCS backward compatibility)"
	case uuid.Microsoft:
		return "Reserved (Microsoft GUID)"
	case uuid.Future:
		return "Reserved (future use)"
	default:
		return "Unknown"
	}
}
