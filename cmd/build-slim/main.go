// Command build-slim converts the IPinfo Lite MMDB into a compact MMDB
// whose records contain only start_ip, end_ip and country_code.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/maxminddb-golang/v2"
)

type slimRecord struct {
	StartIP     string `maxminddb:"start_ip"`
	EndIP       string `maxminddb:"end_ip"`
	CountryCode string `maxminddb:"country_code"`
}

func main() {
	src := flag.String("src", "", "path to the source ipinfo_lite.mmdb")
	dst := flag.String("dst", "", "path to write the slim MMDB")
	flag.Parse()

	if *src == "" || *dst == "" {
		fmt.Fprintln(os.Stderr, "both -src and -dst are required")
		os.Exit(2)
	}
	if err := build(*src, *dst); err != nil {
		log.Fatal(err)
	}
}

func build(src, dst string) error {
	reader, err := maxminddb.Open(src)
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}
	defer reader.Close()

	tree, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "ipinfo_lite_slim",
		Description:             map[string]string{"en": "IPinfo Lite slim database (start_ip, end_ip, country_code)"},
		Languages:               []string{"en"},
		IPVersion:               6,
		RecordSize:              32,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		return fmt.Errorf("create tree: %w", err)
	}

	var (
		networks int
		inserted int
		skipped  int
		sample   slimRecord
		pending  struct {
			start, end netip.Addr
			country    string
		}
	)

	flush := func() error {
		if !pending.start.IsValid() {
			return nil
		}
		record := slimRecord{
			StartIP:     pending.start.String(),
			EndIP:       pending.end.String(),
			CountryCode: pending.country,
		}
		value := mmdbtype.Map{
			"start_ip":     mmdbtype.String(record.StartIP),
			"end_ip":       mmdbtype.String(record.EndIP),
			"country_code": mmdbtype.String(record.CountryCode),
		}
		if err := tree.InsertRange(net.IP(pending.start.AsSlice()), net.IP(pending.end.AsSlice()), value); err != nil {
			return fmt.Errorf("insert range %s-%s: %w", record.StartIP, record.EndIP, err)
		}
		if inserted == 0 {
			sample = record
		}
		inserted++
		return nil
	}

	for result := range reader.Networks() {
		if err := result.Err(); err != nil {
			return fmt.Errorf("iterate source: %w", err)
		}

		var source struct {
			CountryCode string `maxminddb:"country_code"`
		}
		if err := result.Decode(&source); err != nil {
			return fmt.Errorf("decode source record: %w", err)
		}

		prefix := result.Prefix()
		if !prefix.IsValid() {
			return fmt.Errorf("invalid network in source")
		}
		if source.CountryCode == "" {
			skipped++
			continue
		}

		start := prefix.Addr()
		end := lastAddr(prefix)
		networks++

		if pending.start.IsValid() && pending.country == source.CountryCode && pending.end.Next() == start {
			pending.end = end
		} else {
			if err := flush(); err != nil {
				return err
			}
			pending.start = start
			pending.end = end
			pending.country = source.CountryCode
		}

		if networks%500000 == 0 {
			log.Printf("read %d networks, wrote %d ranges", networks, inserted)
		}
	}
	if err := flush(); err != nil {
		return err
	}

	if inserted == 0 {
		return fmt.Errorf("source contains no usable networks")
	}

	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	written, err := tree.WriteTo(out)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("write output: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("rename output: %w", err)
	}

	log.Printf("wrote %s (%d bytes), read %d networks, wrote %d ranges, skipped %d", dst, written, networks, inserted, skipped)
	return verify(dst, sample)
}

func verify(path string, want slimRecord) error {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return fmt.Errorf("open output: %w", err)
	}
	defer reader.Close()

	for _, ip := range []netip.Addr{netip.MustParseAddr(want.StartIP), netip.MustParseAddr(want.EndIP)} {
		result := reader.Lookup(ip)
		if !result.Found() {
			return fmt.Errorf("verify: %s not found in output", ip)
		}
		var got slimRecord
		if err := result.Decode(&got); err != nil {
			return fmt.Errorf("verify: decode output record for %s: %w", ip, err)
		}
		if got != want {
			return fmt.Errorf("verify: record mismatch for %s: got %+v, want %+v", ip, got, want)
		}
	}
	return nil
}

// lastAddr returns the last address in the prefix.
func lastAddr(prefix netip.Prefix) netip.Addr {
	addr := prefix.Addr()
	if addr.Is4() {
		b := addr.As4()
		for i := range 32 - prefix.Bits() {
			b[3-i/8] |= 1 << (i % 8)
		}
		return netip.AddrFrom4(b)
	}
	b := addr.As16()
	for i := range 128 - prefix.Bits() {
		b[15-i/8] |= 1 << (i % 8)
	}
	return netip.AddrFrom16(b)
}
