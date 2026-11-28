// Command build-slim converts the IPinfo Lite MMDB into a compact MMDB
// whose records contain only country_code. The IP range is the network key
// of each record, so start_ip and end_ip are not duplicated in the data.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/netip"
	"os"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/maxminddb-golang/v2"
	"go4.org/netipx"
)

type slimRecord struct {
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
		Description:             map[string]string{"en": "IPinfo Lite slim database (country_code only)"},
		Languages:               []string{"en"},
		IPVersion:               6,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		return fmt.Errorf("create tree: %w", err)
	}

	var (
		inserted int
		skipped  int
		sampleIP netip.Addr
		sample   slimRecord
	)

	for result := range reader.Networks() {
		if err := result.Err(); err != nil {
			return fmt.Errorf("iterate source: %w", err)
		}

		var source slimRecord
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

		value := mmdbtype.Map{
			"country_code": mmdbtype.String(source.CountryCode),
		}
		if err := tree.Insert(netipx.PrefixIPNet(prefix), value); err != nil {
			return fmt.Errorf("insert %s: %w", prefix, err)
		}

		if inserted == 0 {
			sampleIP = prefix.Addr()
			sample = source
		}
		inserted++
		if inserted%500000 == 0 {
			log.Printf("inserted %d networks", inserted)
		}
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

	log.Printf("wrote %s (%d bytes), inserted %d networks, skipped %d", dst, written, inserted, skipped)
	return verify(dst, sampleIP, sample)
}

func verify(path string, ip netip.Addr, want slimRecord) error {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return fmt.Errorf("open output: %w", err)
	}
	defer reader.Close()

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
	return nil
}
