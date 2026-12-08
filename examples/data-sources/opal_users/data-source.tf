data "opal_users" "my_users" {
  cursor          = "cD0yMDIxLTAxLTA2KzAzJTNBMjQlM0E1My40MzQzMjYlMkIwMCUzQTAw"
  include_deleted = false
  page_size       = 200
}