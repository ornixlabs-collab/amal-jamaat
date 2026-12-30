// Command keygen makes the first Owner's account key without a phone and
// without an invite. It prints 12 words and the public key: put the key in
// the server's OWNER_PUBLIC_KEY, write the words down, and on the phone
// use Jamaat > "Restore with my 12 words". Nothing is saved or sent.
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/phrase"
)

func main() {
	words, pub, err := phrase.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "keygen:", err)
		os.Exit(1)
	}
	fmt.Println("Recovery words (write these down, keep them private):")
	fmt.Println("  " + strings.Join(words, " "))
	fmt.Println()
	fmt.Println("OWNER_PUBLIC_KEY=" + base64.StdEncoding.EncodeToString(pub))
}
