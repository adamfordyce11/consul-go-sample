package main

import (
    "time"
    "fmt"
    "os"

    capi "github.com/hashicorp/consul/api"
)

func main() {
    consulAddr := os.Getenv("CONSUL_HTTP_ADDR")
    fmt.Printf("hello, lets connect to Consul at '%s'\n", consulAddr)
    
    client, err := capi.NewClient(capi.DefaultConfig())
    if err != nil {
        panic(err)
    }

    // Start a continuous for loop with a sleep between iterations
    for {
        // similar to the previous curl command to get all services
        // We don't want the meta data that is returned so the middle value is set to `_`
        services, _, err := client.Catalog().Services(nil)
        if err != nil {
            fmt.Printf("failed to return the services from Consul: %v\n", err)
            // Sleep for 5 minutes
            time.Sleep(300 * time.Second)
            continue
        }

        fmt.Printf("there are %d services registered in Consul\n", len(services))

        // Similar to the jq instruction the results can then be filtered out
        // The svc item is of type map[string][]string
        for svc := range services {
            // Get the service details back from Consul, ton't specify any tags: "" and don't specify any query options: nil
            thisSvc, _, err := client.Catalog().Service(svc, "", nil)
            if err != nil {
                fmt.Printf("failed to return the service deails for services '%s': %v\n", svc, err)
                // Sleep for 5 minutes
                time.Sleep(300 * time.Second)
                continue
            }
            fmt.Printf(" - %s @ %s\n", svc, thisSvc[0].ServiceAddress)
        }
        time.Sleep(60 * time.Second)
    }
}
