package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("domain,hasMX,hasSPF,hasDMARC,spfRecord,dmarcRecord\n")
	for scanner.Scan() {
		checkdomain(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error : could'nt read from the input : %v\n", err)
	}
}

func checkdomain(domain string) {

	var hasSPF, hasDMARC, hasMX bool
	var spfRecord, dmarcRecord string

	mxRecords, err := net.LookupMX(domain)

	if err != nil {
		log.Printf("Error :%v\n", err)
	}

	if len(mxRecords) > 0 {
		hasMX = true
	}

	txtRecords, err := net.LookupTXT(domain)
	if err != nil {
		log.Printf("Error :%v\n", err)
	}

	for _, record := range txtRecords {
		if strings.HasPrefix(record, "v=spf1") {
			hasSPF = true
			spfRecord = record
			break
		}
	}
	dmarcrecords, err := net.LookupTXT("_dmarc." + domain)
	if err != nil {
		log.Printf("Error %v\n", err)
	}

	for _, record := range dmarcrecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			hasDMARC = true
			dmarcRecord = record
			break
		}
	}
	fmt.Printf("%v, %v, %v,%v, %v, %v", domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord)
}
