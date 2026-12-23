resource "random_password" "db" {}

data "azurerm_client_config" "current" {}
