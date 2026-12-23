plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
}

rule "pigeonhole_block_file" {
  enabled = true
  files = {
    resource = ["resources.tf"]
  }
}

rule "pigeonhole_manifest_file" {
  enabled = true
}

rule "pigeonhole_resource_file" {
  enabled = false
}
