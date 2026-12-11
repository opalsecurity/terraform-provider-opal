terraform {
  required_providers {
    opal = {
      source  = "opalsecurity/opal"
      version = "3.12.0"
    }
  }
}

provider "opal" {
  server_url = "..." # Optional
}