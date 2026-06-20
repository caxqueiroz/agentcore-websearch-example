resource "aws_bedrockagentcore_gateway" "this" {
  name            = "${var.name_prefix}-gw"
  role_arn        = aws_iam_role.gateway.arn
  protocol_type   = "MCP"
  authorizer_type = "CUSTOM_JWT"

  authorizer_configuration {
    custom_jwt_authorizer {
      discovery_url   = "${local.issuer}/.well-known/openid-configuration"
      allowed_clients = [aws_cognito_user_pool_client.m2m.id]
    }
  }

  protocol_configuration {
    mcp {
      supported_versions = ["2025-06-18"]
    }
  }

  # Gateway role must exist and be assumable before the gateway is created.
  depends_on = [aws_iam_role_policy.gateway]
}
