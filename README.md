# go-cw
Go structs and methods for the ConnectWise REST API

## IMT-specific

This is essentially an &#8220;orphaned fork&#8221; of https://deadbeef.codes/steven/go-cw. That repo is hosted on a Gitea self-hosted Git service that I could not log onto to, which is required to create a true fork.
In fact, even&hellip;
```Shell
go get deadbeef.codes/steven/go-cw
```
&hellip;did not work, so I had to clone it to a local repo and install it manually with:
```Shell
# For your development OS
go install -i deadbeef.codes/steven/go-cw/3.0/connectwise
# To cross-compile for the runtime used by AWS Lambda (if different than your development OS)
sudo env GOOS=linux GOARCH=amd64 go install -i deadbeef.codes/steven/go-cw/3.0/connectwise
```
The package turned out to be, as the original author wrote, &#8220;far from complete&#8221;.
So I had to add much of what we needed for SF2CW.
Since we can't fork the repo and do a pull request, the only way IMT could retain the code I added was to take ownership of this orphaned fork, keeping it in https://github.com/imtlab/go-cw.

&ndash; [Todd Yvega](mailto:todd.yvega@imtglobalinc.com?subject=go-cw), 2020-03-15

Below the following horizontal divider is the README as provided by the original author.

___
Note: This is far from complete, I'm simply adding structs and methods as I have an actual requirement for them. If you add to this, please feel free to send a pull request.

# Installation
```Shell
go get deadbeef.codes/steven/go-cw
```

# Usage
```Go
package main

import (
	"fmt"
	"log"
	"os"

	"deadbeef.codes/steven/go-cw/3.0/connectwise"
)

var cw *connectwise.ConnectwiseSite

func init() {
	publicKey := os.Getenv("gocwpublickey")
	privateKey := os.Getenv("gocwprivatekey")
	site := os.Getenv("gocwsite")
	company := os.Getenv("gocwcompany")

	cw = connectwise.NewSite(site, publicKey, privateKey, company)
}

func main() {

	co, err := cw.GetCompanyByID(2)
	if err != nil {
		log.Fatal("could not get company 2: %g", err)
	}

	//Refer to the Connectwise API documentation to see what fields are available
	fmt.Println(co.Name)
	fmt.Println(co.DefaultContact.Name)
}
```
