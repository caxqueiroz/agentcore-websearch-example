# The Web Search connector target is created via the AWS CLI: the AWS Terraform
# provider's aws_bedrockagentcore_gateway_target resource does not (yet) expose
# the built-in "connector" target type. Wrapping the CLI in a terraform_data
# resource keeps the target inside the normal apply/destroy lifecycle.
resource "terraform_data" "web_search_target" {
  triggers_replace = {
    gateway_id  = aws_bedrockagentcore_gateway.this.gateway_id
    region      = var.region
    profile     = coalesce(var.profile, "")
    target_name = "web-search-tool"
    config_hash = filesha256("${path.module}/target-config.json")
  }

  provisioner "local-exec" {
    when        = create
    interpreter = ["/bin/bash", "-c"]
    command     = <<-EOT
      set -euo pipefail
      PROFILE_ARG=""
      [ -n "${self.triggers_replace.profile}" ] && PROFILE_ARG="--profile ${self.triggers_replace.profile}"
      aws bedrock-agentcore-control create-gateway-target $PROFILE_ARG \
        --region "${self.triggers_replace.region}" \
        --gateway-identifier "${self.triggers_replace.gateway_id}" \
        --name "${self.triggers_replace.target_name}" \
        --target-configuration "file://${path.module}/target-config.json" \
        --credential-provider-configurations '[{"credentialProviderType":"GATEWAY_IAM_ROLE"}]'
    EOT
  }

  provisioner "local-exec" {
    when        = destroy
    interpreter = ["/bin/bash", "-c"]
    command     = <<-EOT
      set -euo pipefail
      PROFILE_ARG=""
      [ -n "${self.triggers_replace.profile}" ] && PROFILE_ARG="--profile ${self.triggers_replace.profile}"
      TID=$(aws bedrock-agentcore-control list-gateway-targets $PROFILE_ARG \
        --region "${self.triggers_replace.region}" \
        --gateway-identifier "${self.triggers_replace.gateway_id}" \
        --query "items[?name=='${self.triggers_replace.target_name}'].targetId | [0]" \
        --output text)
      if [ -n "$TID" ] && [ "$TID" != "None" ]; then
        aws bedrock-agentcore-control delete-gateway-target $PROFILE_ARG \
          --region "${self.triggers_replace.region}" \
          --gateway-identifier "${self.triggers_replace.gateway_id}" \
          --target-id "$TID"
        # Wait until the target is fully deleted. The gateway delete that
        # follows also reaps targets, and racing it while the target is still
        # in "Deleting" state fails with a ValidationException.
        for _ in $(seq 1 60); do
          ST=$(aws bedrock-agentcore-control list-gateway-targets $PROFILE_ARG \
            --region "${self.triggers_replace.region}" \
            --gateway-identifier "${self.triggers_replace.gateway_id}" \
            --query "items[?targetId=='$TID'].status | [0]" \
            --output text 2>/dev/null || echo "None")
          if [ -z "$ST" ] || [ "$ST" = "None" ]; then break; fi
          sleep 3
        done
      fi
    EOT
  }

  depends_on = [aws_bedrockagentcore_gateway.this]
}
