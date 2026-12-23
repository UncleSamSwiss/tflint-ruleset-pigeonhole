module "network" {
  source = "./modules/network"
}

# Several module blocks can share one Child module.
module "network_secondary" {
  source = "./modules/network"
}
