# Configures required provider constraints, specifying source and version for the aws plugin.
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

# Admin user for attacker account operations (analogous to prod's admin_user_for_cleanup)
# resource defines an infrastructure block; here creating an IAM User with force_destroy enabled.
resource "aws_iam_user" "admin_user" {
  force_destroy = true
  name          = "pl-attacker-admin-user"

  tags = {
    Name        = "pl-attacker-admin-user"
    Environment = "attacker"
    Purpose     = "attacker-admin"
  }
}

# aws_iam_user_policy_attachment links a policy (like AdministratorAccess) to the target IAM user principal.
resource "aws_iam_user_policy_attachment" "admin_user" {
  user       = aws_iam_user.admin_user.name
  policy_arn = "arn:aws:iam::aws:policy/AdministratorAccess"
}

# aws_iam_access_key generates static access credentials (Access Key ID and Secret Access Key) for the IAM user.
resource "aws_iam_access_key" "admin_user" {
  user = aws_iam_user.admin_user.name
}
