



# resource "aws_iam_role_policy" "bucket_reader_trust" {
#   name = "bucket_reader_trust"
#   role = var.bucket_reader_role_name  # passed in from iam_hub module output

#   policy = templatefile("${path.module}/assume.tpl", {
#     spoke_accounts = var.spoke_accounts
#      iam_role_spoke  = var.iam_role_spoke
#   })
# }

# resource "aws_iam_role_policy" "bucket_reader_trust" {
#   name = "bucket_reader_trust"
#   role = var.bucket_reader_role_name

#   policy = jsonencode({
#     Version = "2012-10-17"
#     Statement = [
#       {
#         Effect = "Allow"
#         Principal = {
#           Service = "lambda.amazonaws.com"
#           AWS = [
#             for acct in var.spoke_accounts :
#             "arn:aws:iam::${acct}:role/${var.iam_role_spoke}"
#           ]
#         }
#         Action = "sts:AssumeRole"
#       }
#     ]
#   })
# }


resource "aws_iam_role_policy" "send_spoke_sqs" {
  role = var.bucket_reader_role_name
  policy = jsonencode({
    "Version": "2012-10-17",
    "Statement": [
      {
        "Effect": "Allow",
        "Action": [
          "sqs:ReceiveMessage",
          "sqs:DeleteMessage",
          "sqs:GetQueueAttributes",
          "sqs:SendMessage"
        ],
        "Resource": flatten([
          for account_id in var.spoke_accounts : [
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-requests-test",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-work",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-lev",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-orac",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-smart",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-bambi",
            "arn:aws:sqs:eu-west-2:${account_id}:workflow-crossaccount-workaworka"
          ]
        ])
      }
    ]
  })
}
resource "aws_iam_role_policy" "esc_invoke" {
  name = "assume-ecs-invoker-role"
  role = var.bucket_reader_role_name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = "sts:AssumeRole"
        Resource = [
          for account_id in var.spoke_accounts :
          "arn:aws:iam::${account_id}:role/ecs_task_invoker_role"
        ]
      }
    ]
  })
}
variable "worker_role_tag" {
  description = "Value of the Role tag used to scope self-termination to this worker pool"
  type        = string
  default     = "time-to-go"
}

data "aws_iam_policy_document" "self_terminate" {
  statement {
    effect    = "Allow"
    actions   = ["ec2:TerminateInstances"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "ec2:ResourceTag/Role"
      values   = [var.worker_role_tag]
    }
  }
}
resource "aws_iam_role_policy" "time-to-go" {
  name = "time-2-go"
  role = var.bucket_reader_role_name
  policy = data.aws_iam_policy_document.self_terminate.json
}
# resource "aws_iam_role_policy" "send_spoke_sqs" {
#   role = var.bucket_reader_role_name
#   policy = templatefile("${path.module}/send_spoke_sqs.tpl" , {
#     spoke_accounts = var.spoke_accounts
#   })
# }


resource "aws_iam_role_policy_attachment" "bucket_permissions" {
  role       = var.bucket_reader_role_name
  policy_arn = aws_iam_policy.bucket_permissions.arn
}

resource "aws_iam_policy" "bucket_permissions" {
  #role = var.bucket_reader_role_name
  name = "the_bucket_dealer-bucket-permissions"
  policy = templatefile("${path.module}/bucket_permissions.tpl" , {
    s3_source_bucket_arn = var.s3_source_bucket_arn
    s3_file_bucket_arn = var.s3_file_bucket_arn
    s3_output_bucket_arn = var.s3_output_bucket_arn
    s3_backfill_bucket_arn = var.s3_backfill_bucket_arn
    s3_output_bucket_ash_cache_arn = var.s3_output_bucket_ash_cache_arn
    s3_output_bucket_ash_store_arn = var.s3_output_bucket_ash_store_arn
    s3_output_bucket_deed_cache_arn = var.s3_output_bucket_deed_cache_arn
    s3_output_bucket_deed_store_arn = var.s3_output_bucket_deed_store_arn
    s3_output_bucket_green_cache_arn = var.s3_output_bucket_green_cache_arn
    s3_output_bucket_green_store_arn = var.s3_output_bucket_green_store_arn
    s3_output_bucket_work_cache_arn = var.s3_output_bucket_work_cache_arn
    s3_output_bucket_work_store_arn = var.s3_output_bucket_work_store_arn
    s3_output_bucket_lev_cache_arn = var.s3_output_bucket_lev_cache_arn
    s3_output_bucket_lev_store_arn = var.s3_output_bucket_lev_store_arn
    s3_output_bucket_orac_cache_arn = var.s3_output_bucket_orac_cache_arn
    s3_output_bucket_orac_store_arn = var.s3_output_bucket_orac_store_arn
    s3_output_bucket_smart_cache_arn = var.s3_output_bucket_smart_cache_arn
    s3_output_bucket_smart_store_arn = var.s3_output_bucket_smart_store_arn
    s3_output_bucket_bambi_cache_arn = var.s3_output_bucket_bambi_cache_arn
    s3_output_bucket_bambi_store_arn = var.s3_output_bucket_bambi_store_arn
    s3_output_bucket_workaworka_cache_arn = var.s3_output_bucket_workaworka_cache_arn
    s3_output_bucket_workaworka_store_arn = var.s3_output_bucket_workaworka_store_arn
    s3_output_bucket_brez_cache_arn = var.s3_output_bucket_brez_cache_arn
    s3_output_bucket_brez_store_arn = var.s3_output_bucket_brez_store_arn
    s3_output_bucket_recruit_cache_arn = var.s3_output_bucket_recruit_cache_arn
    s3_output_bucket_recruit_store_arn = var.s3_output_bucket_recruit_store_arn
    s3_output_bucket_tailor_cache_arn = var.s3_output_bucket_tailor_cache_arn
    s3_output_bucket_tailor_store_arn = var.s3_output_bucket_tailor_store_arn
    s3_output_bucket_rip_cache_arn = var.s3_output_bucket_rip_cache_arn
    s3_output_bucket_rip_store_arn = var.s3_output_bucket_rip_store_arn
    s3_output_bucket_pin_cache_arn = var.s3_output_bucket_pin_cache_arn
    s3_output_bucket_pin_store_arn = var.s3_output_bucket_pin_store_arn
    s3_output_bucket_zoho_cache_arn = var.s3_output_bucket_zoho_cache_arn
    s3_output_bucket_zoho_store_arn = var.s3_output_bucket_zoho_store_arn
    s3_output_bucket_jazz_cache_arn = var.s3_output_bucket_jazz_cache_arn
    s3_output_bucket_jazz_store_arn = var.s3_output_bucket_jazz_store_arn
    s3_output_bucket_dov_cache_arn = var.s3_output_bucket_dov_cache_arn
    s3_output_bucket_dov_store_arn = var.s3_output_bucket_dov_store_arn
    s3_output_bucket_vite_cache_arn = var.s3_output_bucket_vite_cache_arn
    s3_output_bucket_vite_store_arn = var.s3_output_bucket_vite_store_arn
    s3_output_bucket_gem_cache_arn = var.s3_output_bucket_gem_cache_arn
    s3_output_bucket_gem_store_arn = var.s3_output_bucket_gem_store_arn
    s3_output_bucket_home_cache_arn = var.s3_output_bucket_home_cache_arn
    s3_output_bucket_home_store_arn = var.s3_output_bucket_home_store_arn
    s3_output_bucket_pers_cache_arn = var.s3_output_bucket_pers_cache_arn
    s3_output_bucket_pers_store_arn = var.s3_output_bucket_pers_store_arn
    s3_output_bucket_kek_cache_arn = var.s3_output_bucket_kek_cache_arn
    s3_output_bucket_kek_store_arn = var.s3_output_bucket_kek_store_arn
    s3_output_bucket_hrm_cache_arn = var.s3_output_bucket_hrm_cache_arn
    s3_output_bucket_hrm_store_arn = var.s3_output_bucket_hrm_store_arn
    s3_output_bucket_sf_cache_arn = var.s3_output_bucket_sf_cache_arn
    s3_output_bucket_sf_store_arn = var.s3_output_bucket_sf_store_arn
    s3_output_bucket_mana_cache_arn = var.s3_output_bucket_mana_cache_arn
    s3_output_bucket_mana_store_arn = var.s3_output_bucket_mana_store_arn
    s3_output_bucket_icim_cache_arn = var.s3_output_bucket_icim_cache_arn
    s3_output_bucket_icim_store_arn = var.s3_output_bucket_icim_store_arn
    
  })
}

resource "aws_iam_role_policy_attachment" "bucket_permissions2" {
  role       = var.bucket_reader_role_name
  policy_arn = aws_iam_policy.bucket_permissions2.arn
}
resource "aws_iam_policy" "bucket_permissions2" { 
   name = "so_many_buckets_so_little_time"
   policy = templatefile("${path.module}/bucket_permissions2.tpl" , { 
    s3_output_bucket_cvlib_cache_arn = var.s3_output_bucket_cvlib_cache_arn
    s3_output_bucket_cvlib_store_arn = var.s3_output_bucket_cvlib_store_arn
    s3_output_bucket_adzu_cache_arn = var.s3_output_bucket_adzu_cache_arn
    s3_output_bucket_adzu_store_arn = var.s3_output_bucket_adzu_store_arn
    s3_output_bucket_total_cache_arn = var.s3_output_bucket_total_cache_arn
    s3_output_bucket_total_store_arn = var.s3_output_bucket_total_store_arn
    s3_output_bucket_reed_cache_arn = var.s3_output_bucket_reed_cache_arn
    s3_output_bucket_reed_store_arn = var.s3_output_bucket_reed_store_arn
   })
}

resource "aws_iam_role_policy_attachment" "db_permissions" {
  role       = var.bucket_reader_role_name
  policy_arn = aws_iam_policy.dynamodb_permissions.arn
}
resource "aws_iam_policy" "dynamodb_permissions" {
  #role = var.bucket_reader_role_name
  name = "the_bucket_dealer-db-permissions"
  policy = templatefile("${path.module}/dynamodb.tpl" , {
    hub_account = var.hub_account
    filepool_table = var.file_pool_table
    accountpool_table = var.account_pool_table
    filepool_table_deed = var.file_pool_table_deed
    accountpool_table_deed = var.account_pool_table_deed
    file_pool_table_ash = var.file_pool_table_ash
    file_pool_table_green = var.file_pool_table_green
    accountpool_table_work = var.account_pool_table_work
    #account_pool_table_stream_arn = var.account_pool_table_stream_arn
    accountpool_table_lev = var.account_pool_table_lev
    account_pool_table_stream_lev_arn = var.account_pool_table_stream_lev_arn
    accountpool_table_orac = var.account_pool_table_orac
    accountpool_table_smart = var.account_pool_table_smart
    accountpool_table_bambi = var.account_pool_table_bambi
    accountpool_table_workaworka = var.account_pool_table_workaworka
    accountpool_table_icim = var.account_pool_table_icim
    accountpool_table_adzu = var.account_pool_table_adzu
    accountpool_table_cvlib = var.account_pool_table_cvlib
    accountpool_table_total = var.account_pool_table_total
  })
}

#TODO add sqs queue for hub
# resource "aws_iam_role_policy" "sqs_permissions" {
#   role = aws_iam_role.bucket_reader_main.name
#   policy = templatefile("${path.module}/sqs_permissions.tpl" , {
#    aws_account = var.hub_account
#   })
# }



# resource "aws_iam_role_policy" "sqs_coordinator_permissions" {
#   role = var.bucket_reader_role_name
#   policy = templatefile("${path.module}/sqs_hub_permissions.tpl" , {
#     aws_account  = data.aws_caller_identity.current.account_id
#     sqs_workflow_coordinator = var.bucket_reader_main_arn
#   })
# }
resource "aws_iam_role_policy_attachment" "sqs_permissions" {
  role       = var.bucket_reader_role_name
  policy_arn = aws_iam_policy.sqs_coordinator_permissions.arn
}
resource "aws_iam_policy" "sqs_coordinator_permissions" {
  #role = var.bucket_reader_role_name
  name = "the_bucket_dealer-sqs-permissions"
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "sqs:ReceiveMessage",
          "sqs:DeleteMessage",
          "sqs:GetQueueAttributes",
          "sqs:SendMessage",
          "sqs:ChangeMessageVisibility"
        ]
        Resource = [ var.sqs_coordinator_arn_orac,var.sqs_coordinator_arn , var.sqs_deadletter_arn , var.sqs_coordinator_arn_deed ,
         var.sqs_coordinator_arn_work , var.sqs_coordinator_arn_lev , var.sqs_coordinator_arn_smart ,var.sqs_coordinator_arn_bambi , 
         var.sqs_coordinator_arn_workaworka ,var.sqs_coordinator_arn_green , var.sqs_coordinator_arn_ash, 
         var.sqs_coordinator_arn_brez , var.sqs_coordinator_arn_recruit, var.sqs_coordinator_arn_tailor, var.sqs_coordinator_arn_rip , 
         var.sqs_coordinator_arn_pin , var.sqs_coordinator_arn_zoho , var.sqs_coordinator_arn_jazz, 
         var.sqs_coordinator_arn_dov , var.sqs_coordinator_arn_vite , var.sqs_coordinator_arn_gem, 
         var.sqs_coordinator_arn_home , var.sqs_coordinator_arn_pers ,
         var.sqs_coordinator_arn_kek, var.sqs_coordinator_arn_hrm, 
         var.sqs_coordinator_arn_mana ,var.sqs_coordinator_arn_sf, var.sqs_coordinator_arn_reed ]  # pass the actual SQS ARN directly
      }
    ]
  })
}


resource "aws_iam_role_policy_attachment" "lambda_exec" {
  role = var.bucket_reader_role_name
  policy_arn = data.aws_iam_policy.lambda_basic_execution.arn
}


resource "aws_iam_policy" "hub_assume_spoke_invoker" {
  name = var.bucket_reader_role_name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "AssumeSpokeinvokerRole"
        Effect = "Allow"
        Action = "sts:AssumeRole"
        Resource = [
          for acct in var.spoke_accounts :
          "arn:aws:iam::${acct}:role/ecs_task_invoker_role"
        ]
      }
    ]
  })
}
 
resource "aws_iam_role_policy" "events_put" {
  role = var.bucket_reader_role_name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "events:PutEvents"
        ]
        Resource = [
          "arn:aws:events:${data.aws_region.current.name}:${data.aws_caller_identity.current.account_id}:event-bus/default"
        ]
      }
    ]
  })
}