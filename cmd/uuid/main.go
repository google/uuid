package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	version = flag.String("v", "4", "UUID version to generate: 1, 2, 3, 4, 5, 6, 7")
	parse   = flag.String("d", "", "Parse given UUID. ('-' for STDIN)")
	name    = flag.String("n", "", "Name for v3/v5 (required)")
	space   = flag.String("ns", "dns", "Namespace for v3/v5: dns, url, oid, x500")
	domain  = flag.String("domain", "person", "Domain for v2: person, group, org")
	id      = flag.Uint("id", 0, "ID for v2 (default: UID/GID for person/group)")
)

func namespace() uuid.UUID {
	switch strings.ToLower(*space) {
	case "dns":
		return uuid.NameSpaceDNS
	case "url":
		return uuid.NameSpaceURL
	case "oid":
		return uuid.NameSpaceOID
	case "x500":
		return uuid.NameSpaceX500
	default:
		log.Fatalf("unknown namespace: %s", *space)
	}
	return uuid.Nil
}

func generate() uuid.UUID {
	switch *version {
	case "1":
		u, err := uuid.NewUUID()
		if err != nil {
			log.Fatal(err)
		}
		return u
	case "2":
		d := uuid.Person
		switch strings.ToLower(*domain) {
		case "person":
			d = uuid.Person
		case "group":
			d = uuid.Group
		case "org":
			d = uuid.Org
		default:
			log.Fatalf("unknown domain: %s", *domain)
		}
		var u uuid.UUID
		var err error
		if *id == 0 && d == uuid.Person {
			u, err = uuid.NewDCEPerson()
		} else if *id == 0 && d == uuid.Group {
			u, err = uuid.NewDCEGroup()
		} else {
			u, err = uuid.NewDCESecurity(d, uint32(*id))
		}
		if err != nil {
			log.Fatal(err)
		}
		return u
	case "3":
		if *name == "" {
			log.Fatal("v3 requires -n <name>")
		}
		return uuid.NewMD5(namespace(), []byte(*name))
	case "4":
		return uuid.New()
	case "5":
		if *name == "" {
			log.Fatal("v5 requires -n <name>")
		}
		return uuid.NewSHA1(namespace(), []byte(*name))
	case "6":
		u, err := uuid.NewV6()
		if err != nil {
			log.Fatal(err)
		}
		return u
	case "7":
		u, err := uuid.NewV7()
		if err != nil {
			log.Fatal(err)
		}
		return u
	default:
		log.Fatalf("unsupported version: %s", *version)
	}
	return uuid.Nil
}

func parseUUID(s string) {
	u, err := uuid.Parse(strings.TrimSpace(s))
	if err != nil {
		log.Fatalf("invalid UUID: %v", err)
	}

	// SIV: 16 bytes interpreted as a big-endian integer
	siv := new(big.Int).SetBytes(u[:])

	fmt.Printf("encode: STR:     %s\n", u)
	fmt.Printf("        SIV:     %s\n", siv.String())

	variantStr := "DCE 1.1, ISO/IEC 11578:1996"
	if u.Variant() != uuid.RFC4122 {
		variantStr = fmt.Sprintf("%v", u.Variant())
	}

	versionStr := ""
	switch u.Version() {
	case 1:
		versionStr = "1 (time and node based)"
	case 2:
		versionStr = "2 (DCE security)"
	case 3:
		versionStr = "3 (name based, MD5)"
	case 4:
		versionStr = "4 (random data based)"
	case 5:
		versionStr = "5 (name based, SHA-1)"
	case 6:
		versionStr = "6 (time, reordered)"
	case 7:
		versionStr = "7 (UNIX time based)"
	default:
		versionStr = fmt.Sprintf("%d", u.Version())
	}

	fmt.Printf("decode: variant: %s\n", variantStr)
	fmt.Printf("        version: %s\n", versionStr)

	switch u.Version() {
	case 1, 6:
		t := u.Time()
		sec, nsec := t.UnixTime()
		ts := time.Unix(sec, nsec).UTC()
		fmt.Printf("        content: time:  %s\n", ts.Format("2006-01-02 15:04:05.000000"))

		clock := (uint16(u[8])<<8 | uint16(u[9])) & 0x3FFF
		fmt.Printf("                 clock: %d (usually random)\n", clock)

		node := u[10:]
		global := (node[0] & 0x01) == 0
		nodeStr := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			node[0], node[1], node[2], node[3], node[4], node[5])
		if global {
			nodeStr += " (global unicast)"
		} else {
			nodeStr += " (local)"
		}
		fmt.Printf("                 node:  %s\n", nodeStr)

	case 7:
		// Timestamp: primeiros 48 bits (6 bytes), milissegundos Unix
		ms := int64(u[0])<<40 | int64(u[1])<<32 | int64(u[2])<<24 |
			int64(u[3])<<16 | int64(u[4])<<8 | int64(u[5])
		ts := time.UnixMilli(ms).UTC()
		fmt.Printf("        content: time:   %s\n", ts.Format("2006-01-02 15:04:05.000"))

		// Random: nibble baixo do byte 6 + bytes 7..15 (74 bits)
		randBytes := []byte{u[6] & 0x0F}
		randBytes = append(randBytes, u[7:]...)
		var randParts []string
		for _, b := range randBytes {
			randParts = append(randParts, fmt.Sprintf("%02X", b))
		}
		fmt.Printf("                 random: %s\n", strings.Join(randParts, ":"))

	default:
		contentHex := strings.ToUpper(strings.ReplaceAll(u.String(), "-", ""))
		var contentParts []string
		for i := 0; i < len(contentHex); i += 2 {
			contentParts = append(contentParts, contentHex[i:i+2])
		}
		fmt.Printf("        content: %s\n", strings.Join(contentParts, ":"))

		if u.Version() == 3 || u.Version() == 5 {
			alg := "MD5"
			if u.Version() == 5 {
				alg = "SHA-1"
			}
			fmt.Printf("                 (not decipherable: %s message digest only)\n", alg)
		}
	}
}

func main() {
	flag.Parse()

	if *parse != "" {
		var s string
		if *parse == "-" {
			b := make([]byte, 0, 64)
			buf := make([]byte, 64)
			for {
				n, err := os.Stdin.Read(buf)
				b = append(b, buf[:n]...)
				if err != nil {
					break
				}
			}
			s = string(b)
		} else {
			s = *parse
		}
		parseUUID(s)
		return
	}

	u := generate()
	fmt.Printf("%s\n", u)
}
