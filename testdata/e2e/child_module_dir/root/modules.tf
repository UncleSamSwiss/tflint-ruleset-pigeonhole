module "network" {
  source = "./modules/network"
}

module "network_again" {
  source = "./modules/network"
}

module "flat" {
  source = "./flat"
}

module "naming" {
  source  = "Azure/naming/azurerm"
  version = "0.4.0"
}
