

data "archive_file" "requests_hub_layer" {
  type        = "zip"
  source_dir  = "${path.root}/module/sources/layer"
  output_path = "${path.root}/module/sources/python.zip"
}

data "archive_file" "curl_layer" {
  type        = "zip"
  source_dir  = "${path.root}/module/sources/layer_curl"
  output_path = "${path.root}/module/sources/python_curl.zip"
}


data "archive_file" "orchestrator_path" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator/orchestrator.py"
    output_path = "${path.root}/module/sources/orchestrator/orchestrator.zip"
}

data "archive_file" "orchestrator_path_deed" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_deed/orchestrator_deed.py"
    output_path = "${path.root}/module/sources/orchestrator_deed/orchestrator_deed.zip"
}

data "archive_file" "orchestrator_path_backfill" {
    type = "zip"
    source_file = "${path.root}/module/sources/backfill_orchestrator/backfill_orchestrator.py"
    output_path = "${path.root}/module/sources/backfill_orchestrator/backfill_orchestrator.zip"
}

data "archive_file" "orchestrator_path_work" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_work/orchestrator_work.py"
    output_path = "${path.root}/module/sources/orchestrator_work/orchestrator_work.zip"
}

data "archive_file" "seek_work_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_work_posts/seek_work_posts.py"
    output_path = "${path.root}/module/sources/seek_work_posts/seek_work_posts.zip"
}

data "archive_file" "orchestrator_path_lev" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_lev/orchestrator_lev.py"
    output_path = "${path.root}/module/sources/orchestrator_lev/orchestrator_lev.zip"
}

data "archive_file" "orchestrator_path_orac" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_orac/orchestrator_orac.py"
    output_path = "${path.root}/module/sources/orchestrator_orac/orchestrator_orac.zip"
}

data "archive_file" "orchestrator_path_smart" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_smart/orchestrator_smart.py"
    output_path = "${path.root}/module/sources/orchestrator_smart/orchestrator_smart.zip"
}

data "archive_file" "orchestrator_path_bambi" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_bambi/orchestrator_bambi.py"
    output_path = "${path.root}/module/sources/orchestrator_bambi/orchestrator_bambi.zip"
}

data "archive_file" "orchestrator_path_workaworka" {
    type = "zip"
    source_file = "${path.root}/module/sources/orchestrator_workaworka/orchestrator_workaworka.py"
    output_path = "${path.root}/module/sources/orchestrator_workaworka/orchestrator_workaworka.zip"
}

data "archive_file" "seek_smart_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_smart_posts/seek_smart_posts.py"
    output_path = "${path.root}/module/sources/seek_smart_posts/seek_smart_posts.zip"
}

data "archive_file" "seek_bambi_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_bambi_posts/seek_bambi_posts.py"
    output_path = "${path.root}/module/sources/seek_bambi_posts/seek_bambi_posts.zip"
}

data "archive_file" "seek_workaworka_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_workab_posts/seek_workab_posts.py"
    output_path = "${path.root}/module/sources/seek_workab_posts/seek_workab_posts.zip"
}

data "archive_file" "seek_green_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_green_posts/seek_green_posts.py"
    output_path = "${path.root}/module/sources/seek_green_posts/seek_green_posts.zip"
}

data "archive_file" "seek_ash_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_ash_posts/seek_ash_posts.py"
    output_path = "${path.root}/module/sources/seek_ash_posts/seek_ash_posts.zip"
}

data "archive_file" "seek_brez_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_brez_posts/seek_brez_posts.py"
    output_path = "${path.root}/module/sources/seek_brez_posts/seek_brez_posts.zip"
}

data "archive_file" "seek_recruit_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_recruit_posts/seek_recruit_posts.py"
    output_path = "${path.root}/module/sources/seek_recruit_posts/seek_recruit_posts.zip"
}

data "archive_file" "seek_tailor_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_tailor_posts/seek_tailor_posts.py"
    output_path = "${path.root}/module/sources/seek_tailor_posts/seek_tailor_posts.zip"
}

data "archive_file" "seek_rip_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_rip_posts/seek_rip_posts.py"
    output_path = "${path.root}/module/sources/seek_rip_posts/seek_rip_posts.zip"
}

data "archive_file" "seek_pin_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_pin_posts/seek_pin_posts.py"
    output_path = "${path.root}/module/sources/seek_pin_posts/seek_pin_posts.zip"
}

data "archive_file" "seek_zoho_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_zoho_posts/seek_zoho_posts.py"
    output_path = "${path.root}/module/sources/seek_zoho_posts/seek_zoho_posts.zip"
}

data "archive_file" "seek_jazz_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_jazz_posts/seek_jazz_posts.py"
    output_path = "${path.root}/module/sources/seek_jazz_posts/seek_jazz_posts.zip"
}

data "archive_file" "seek_dov_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_dov_posts/seek_dov_posts.py"
    output_path = "${path.root}/module/sources/seek_dov_posts/seek_dov_posts.zip"
}

data "archive_file" "seek_gem_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_gem_posts/seek_gem_posts.py"
    output_path = "${path.root}/module/sources/seek_gem_posts/seek_gem_posts.zip"
}

data "archive_file" "seek_vite_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_vite_posts/seek_vite_posts.py"
    output_path = "${path.root}/module/sources/seek_vite_posts/seek_vite_posts.zip"
}

data "archive_file" "seek_home_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_home_posts/seek_home_posts.py"
    output_path = "${path.root}/module/sources/seek_home_posts/seek_home_posts.zip"
}

data "archive_file" "seek_pers_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_pers_posts/seek_pers_posts.py"
    output_path = "${path.root}/module/sources/seek_pers_posts/seek_pers_posts.zip"
}

data "archive_file" "seek_kek_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_kek_posts/seek_kek_posts.py"
    output_path = "${path.root}/module/sources/seek_kek_posts/seek_kek_posts.zip"
}

data "archive_file" "seek_hrm_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_hrm_posts/seek_hrm_posts.py"
    output_path = "${path.root}/module/sources/seek_hrm_posts/seek_hrm_posts.zip"
}

data "archive_file" "seek_sf_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_sf_posts/seek_sf_posts.py"
    output_path = "${path.root}/module/sources/seek_sf_posts/seek_sf_posts.zip"
}

data "archive_file" "seek_mana_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_mana_posts/seek_mana_posts.py"
    output_path = "${path.root}/module/sources/seek_mana_posts/seek_mana_posts.zip"
}

data "archive_file" "seek_cvlib_posts" {
    type = "zip"
    source_file = "${path.root}/module/sources/seek_cvlib_posts/seek_cvlib_posts.py"
    output_path = "${path.root}/module/sources/seek_cvlib_posts/seek_cvlib_posts.zip"
}



resource "aws_lambda_layer_version" "requests_hub_layer" {

    filename         = data.archive_file.requests_hub_layer.output_path
    source_code_hash = data.archive_file.requests_hub_layer.output_base64sha256
    layer_name = "requests_layer_data_source"
    compatible_runtimes = ["python3.14", "python3.13", "python3.12", "python3.11", "python3.10"]

    depends_on = [data.archive_file.requests_hub_layer]
}

resource "aws_lambda_layer_version" "curl" {
  layer_name               = "requests-curl-cffi"
  filename                 = data.archive_file.curl_layer.output_path
  source_code_hash         = data.archive_file.curl_layer.output_base64sha256
  compatible_runtimes = ["python3.14", "python3.13", "python3.12", "python3.11", "python3.10"]
  #compatible_architectures = ["x86_64"]

      depends_on = [data.archive_file.curl_layer]

}

resource "aws_lambda_function" "orchestrator" {
    filename = data.archive_file.orchestrator_path.output_path
    source_code_hash = data.archive_file.orchestrator_path.output_base64sha256

    function_name = "orchestratortest"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    environment {
        variables = {
            account_pool_table= var.account_pool_table
            file_pool_table = var.file_pool_table
        }
    }

    #depends_on = [aws_cloudwatch_log_group.orchestrator]
}

resource "aws_lambda_permission" "allow_sqs_request" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_coordinator_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger" {
  event_source_arn = var.sqs_coordinator_arn
  function_name    = aws_lambda_function.orchestrator.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator]
}

# resource "aws_cloudwatch_log_group" "orchestrator" {
#     name = "/aws/lambda/orchestratortest"
#     retention_in_days = 7
# }

resource "aws_lambda_function" "orchestrator_deed" {
    filename = data.archive_file.orchestrator_path_deed.output_path
    source_code_hash = data.archive_file.orchestrator_path_deed.output_base64sha256

    function_name = "orchestratordeed"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_deed.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    environment {
        variables = {
            account_pool_table_deed= var.account_pool_table_deed
            file_pool_table_deed= var.file_pool_table_deed
        }
    }

    #depends_on = [aws_cloudwatch_log_group.orchestrator]
}

resource "aws_lambda_function" "orchestrator_backfill" {
    
    filename = data.archive_file.orchestrator_path_backfill.output_path
    source_code_hash = data.archive_file.orchestrator_path_backfill.output_base64sha256

    function_name = "backfill_orchestrator"
    role = var.aws_iam_role_main_arn
    handler = "backfill_orchestrator.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    environment {
        variables = {
            account_pool_table_deed= var.account_pool_table_deed
            file_pool_table = var.file_pool_table
        }
    }

    #depends_on = [aws_cloudwatch_log_group.orchestrator]
}


resource "aws_lambda_function" "orchestrator_work" {
    filename = data.archive_file.orchestrator_path_work.output_path
    source_code_hash = data.archive_file.orchestrator_path_work.output_base64sha256

    function_name = "orchestratorwork"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_work.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    environment {
        variables = {
            account_pool_table_work= var.account_pool_table_work
            sqs_queue_id = var.coordinator_work_sqs_queue_id
        }
    }

    #depends_on = [aws_cloudwatch_log_group.orchestrator]
}

resource "aws_lambda_function" "orchestrator_lev" {
    filename = data.archive_file.orchestrator_path_lev.output_path
    source_code_hash = data.archive_file.orchestrator_path_lev.output_base64sha256

    function_name = "orchestratorlev"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_lev.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    environment {
        variables = {
            account_pool_table_lev= var.account_pool_table_lev
            #sqs_queue_id = var.coordinator_work_sqs_queue_id
        }
    }

    depends_on = [aws_cloudwatch_log_group.orchestrator_lev]
}
resource "aws_cloudwatch_log_group" "orchestrator_lev" {
    name = "/aws/lambda/orchestratorlev"
    retention_in_days = 7
}

resource "aws_lambda_function" "seek_work_posts" {
    filename = data.archive_file.seek_work_posts.output_path
    source_code_hash = data.archive_file.seek_work_posts.output_base64sha256
    function_name = "seekworkposts"
    role = var.aws_iam_role_main_arn
    handler = "seek_work_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_work_store_name
            sqs_queue_id = var.coordinator_work_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "orchestrator_orac" {
    
    filename = data.archive_file.orchestrator_path_orac.output_path
    source_code_hash = data.archive_file.orchestrator_path_orac.output_base64sha256
    function_name = "orchestrator_orac"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_orac.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_orac_store_name
            sqs_queue_id = var.sqs_coordinator_orac_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
            account_pool_table_orac= var.account_pool_table_orac_arn
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}


resource "aws_lambda_function" "orchestrator_smart" {
    
    filename = data.archive_file.orchestrator_path_smart.output_path
    source_code_hash = data.archive_file.orchestrator_path_smart.output_base64sha256
    function_name = "orchestrator_smart"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_smart.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_smart_store_name
            sqs_queue_id = var.sqs_coordinator_smart_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
            account_pool_table_smart= var.account_pool_table_smart_arn
            s3_source_bucket = var.s3_output_bucket_smart_store_name
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "orchestrator_bambi" {
    
    filename = data.archive_file.orchestrator_path_bambi.output_path
    source_code_hash = data.archive_file.orchestrator_path_bambi.output_base64sha256
    function_name = "orchestrator_bambi"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_bambi.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_bambi_store_name
            sqs_queue_id = var.sqs_coordinator_bambi_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
            account_pool_table_bambi= var.account_pool_table_bambi_arn
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}
resource "aws_lambda_function" "orchestrator_workaworka" {
    
    filename = data.archive_file.orchestrator_path_workaworka.output_path
    source_code_hash = data.archive_file.orchestrator_path_workaworka.output_base64sha256
    function_name = "orchestrator_workaworka"
    role = var.aws_iam_role_main_arn
    handler = "orchestrator_workaworka.lambda_handler"
    runtime = "python3.13" 
    timeout     = 60
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_workaworka_store_name
            sqs_queue_id = var.sqs_coordinator_workaworka_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
            account_pool_table_worka_worka= var.account_pool_table_workaworka_arn
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_smart_posts" {
    filename = data.archive_file.seek_smart_posts.output_path
    source_code_hash = data.archive_file.seek_smart_posts.output_base64sha256
    function_name = "seeksmartposts"
    role = var.aws_iam_role_main_arn
    handler = "seek_smart_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            s3_output_bucket_name= var.s3_output_bucket_smart_store_name
            //sqs_queue_id = var.sqs_coordinator_smart_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
    memory_size = 356
}

resource "aws_lambda_function" "seek_bambi_posts" {
    filename = data.archive_file.seek_bambi_posts.output_path
    source_code_hash = data.archive_file.seek_bambi_posts.output_base64sha256
    function_name = "seekbambiposts"
    role = var.aws_iam_role_main_arn
    handler = "seek_bambi_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_bambi_store_name
            sqs_queue_id = var.sqs_coordinator_bambi_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_workaworka_posts" {
    filename = data.archive_file.seek_workaworka_posts.output_path
    source_code_hash = data.archive_file.seek_workaworka_posts.output_base64sha256
    function_name = "seekworkaworkaposts"
    role = var.aws_iam_role_main_arn
    handler = "seek_workab_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
   
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_workaworka_store_name
            sqs_queue_id = var.sqs_coordinator_workaworka_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

# here seek green posst behaves like workflow coordinator
resource "aws_lambda_function" "seek_green_posts" {
    filename = data.archive_file.seek_green_posts.output_path
    source_code_hash = data.archive_file.seek_green_posts.output_base64sha256
    function_name = "seek_green_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_green_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_green_cache_name
            sqs_queue_id = var.sqs_coordinator_green_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_ash_posts" {
    filename = data.archive_file.seek_ash_posts.output_path
    source_code_hash = data.archive_file.seek_ash_posts.output_base64sha256
    function_name = "seek_ash_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_ash_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_ash_cache_name
            sqs_queue_id = var.sqs_coordinator_ash_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}
resource "aws_lambda_function" "seek_brez_posts" {
    filename = data.archive_file.seek_brez_posts.output_path
    source_code_hash = data.archive_file.seek_brez_posts.output_base64sha256
    function_name = "seek_brez_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_brez_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_brez_cache_name
            s3_source_bucket= var.s3_output_bucket_brez_store_name
            sqs_queue_id = var.sqs_coordinator_brez_sqs_queue_id
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}
resource "aws_lambda_function" "seek_recruit_posts" {
    filename = data.archive_file.seek_recruit_posts.output_path
    source_code_hash = data.archive_file.seek_recruit_posts.output_base64sha256
    function_name = "seek_recruit_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_recruit_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_recruit_cache_name
            sqs_queue_id = var.sqs_coordinator_recruit_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_recruit_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_tailor_posts" {
    filename = data.archive_file.seek_tailor_posts.output_path
    source_code_hash = data.archive_file.seek_tailor_posts.output_base64sha256
    function_name = "seek_tailor_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_tailor_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_tailor_cache_name
            sqs_queue_id = var.sqs_coordinator_tailor_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_tailor_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}


resource "aws_lambda_function" "seek_rip_posts" {
    filename = data.archive_file.seek_rip_posts.output_path
    source_code_hash = data.archive_file.seek_rip_posts.output_base64sha256
    function_name = "seek_rip_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_rip_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_rip_cache_name
            sqs_queue_id = var.sqs_coordinator_rip_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_rip_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}


resource "aws_lambda_function" "seek_pin_posts" {
    filename = data.archive_file.seek_pin_posts.output_path
    source_code_hash = data.archive_file.seek_pin_posts.output_base64sha256
    function_name = "seek_pin_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_pin_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_pin_cache_name
            sqs_queue_id = var.sqs_coordinator_pin_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_pin_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_zoho_posts" {
    filename = data.archive_file.seek_zoho_posts.output_path
    source_code_hash = data.archive_file.seek_zoho_posts.output_base64sha256
    function_name = "seek_zoho_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_zoho_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_zoho_cache_name
            sqs_queue_id = var.sqs_coordinator_zoho_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_zoho_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_jazz_posts" {
    filename = data.archive_file.seek_jazz_posts.output_path
    source_code_hash = data.archive_file.seek_jazz_posts.output_base64sha256
    function_name = "seek_jazz_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_jazz_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_jazz_cache_name
            sqs_queue_id = var.sqs_coordinator_jazz_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_jazz_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_dov_posts" {
    filename = data.archive_file.seek_dov_posts.output_path
    source_code_hash = data.archive_file.seek_dov_posts.output_base64sha256
    function_name = "seek_dov_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_dov_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_dov_cache_name
            sqs_queue_id = var.sqs_coordinator_dov_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_dov_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_gem_posts" {
    filename = data.archive_file.seek_gem_posts.output_path
    source_code_hash = data.archive_file.seek_gem_posts.output_base64sha256
    function_name = "seek_gem_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_gem_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_gem_cache_name
            sqs_queue_id = var.sqs_coordinator_gem_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_gem_store_name
            
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_vite_posts" {
    filename = data.archive_file.seek_vite_posts.output_path
    source_code_hash = data.archive_file.seek_vite_posts.output_base64sha256
    function_name = "seek_vite_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_vite_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_vite_cache_name
            sqs_queue_id = var.sqs_coordinator_vite_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_vite_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_home_posts" {
    filename = data.archive_file.seek_home_posts.output_path
    source_code_hash = data.archive_file.seek_home_posts.output_base64sha256
    function_name = "seek_home_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_home_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_home_cache_name
            sqs_queue_id = var.sqs_coordinator_home_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_home_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_pers_posts" {
    filename = data.archive_file.seek_pers_posts.output_path
    source_code_hash = data.archive_file.seek_pers_posts.output_base64sha256
    function_name = "seek_pers_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_pers_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_pers_cache_name
            sqs_queue_id = var.sqs_coordinator_pers_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_pers_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_kek_posts" {
    filename = data.archive_file.seek_kek_posts.output_path
    source_code_hash = data.archive_file.seek_kek_posts.output_base64sha256
    function_name = "seek_kek_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_kek_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_kek_cache_name
            sqs_queue_id = var.sqs_coordinator_kek_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_kek_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_hrm_posts" {
    filename = data.archive_file.seek_hrm_posts.output_path
    source_code_hash = data.archive_file.seek_hrm_posts.output_base64sha256
    function_name = "seek_hrm_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_hrm_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_hrm_cache_name
            sqs_queue_id = var.sqs_coordinator_hrm_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_hrm_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_mana_posts" {
    filename = data.archive_file.seek_mana_posts.output_path
    source_code_hash = data.archive_file.seek_mana_posts.output_base64sha256
    function_name = "seek_mana_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_mana_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_mana_cache_name
            sqs_queue_id = var.sqs_coordinator_mana_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_mana_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_sf_posts" {
    filename = data.archive_file.seek_sf_posts.output_path
    source_code_hash = data.archive_file.seek_sf_posts.output_base64sha256
    function_name = "seek_sf_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_sf_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.requests_hub_layer.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_sf_cache_name
            sqs_queue_id = var.sqs_coordinator_sf_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_sf_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}

resource "aws_lambda_function" "seek_cvlib_posts" {
    filename = data.archive_file.seek_cvlib_posts.output_path
    source_code_hash = data.archive_file.seek_cvlib_posts.output_base64sha256
    function_name = "seek_cvlib_posts"
    role = var.aws_iam_role_main_arn
    handler = "seek_cvlib_posts.lambda_handler"
    runtime = "python3.13" 
    timeout     = 900
    layers = [aws_lambda_layer_version.curl.arn]
    memory_size = 356
    environment {
        variables = {
            RoleArn = var.aws_iam_role_main_arn
            output_bucket= var.s3_output_bucket_cvlib_cache_name
            sqs_queue_id = var.sqs_coordinator_cvlib_sqs_queue_id
            s3_source_bucket = var.s3_output_bucket_cvlib_store_name
            //TODO : if sqs_deadletter_arn = var.sqs_deadletter_arn it means parsing has gone wrong
        }
    }
    #depends_on = [aws_cloudwatch_log_group.processor]
}


resource "aws_lambda_permission" "allow_sqs_request_deed" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_deed.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_deed_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_deed" {
  event_source_arn = var.sqs_cordinator_deed_arn
  function_name    = aws_lambda_function.orchestrator_deed.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_deed]
}


# resource "aws_lambda_event_source_mapping" "ddb_stream_trigger_work" {
#   event_source_arn  = var.account_pool_table_stream_arn
#   function_name     = aws_lambda_function.orchestrator_work.arn
#   starting_position = "LATEST"
#   batch_size        = 10
#   enabled           = var.polling_enabled

#   filter_criteria {
#     filter {
#       pattern = jsonencode({
#         dynamodb = {
#           NewImage = {
#             status = { S = ["FREE"] }
#           }
#         }
#       })
#     }
#   }
# }

resource "aws_lambda_permission" "allow_eventbridge"{
  statement_id  = "AllowEventBridgeInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_work.function_name
  principal     = "events.amazonaws.com"
  source_arn    = var.eventbridge_rule_arn
}


resource "aws_lambda_permission" "allow_sqs_request_work" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_work.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_coordinator_work_arn
}

resource "aws_lambda_event_source_mapping" "sqs_trigger_work" {
  event_source_arn = var.sqs_coordinator_work_arn  
  function_name    = aws_lambda_function.orchestrator_work.arn
  batch_size       = 1  
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_work]
}



resource "aws_lambda_permission" "allow_sqs_request_orac" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_orac.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_orac_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_orac" {
  event_source_arn = var.sqs_cordinator_orac_arn
  function_name    = aws_lambda_function.orchestrator_orac.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_orac]
}


resource "aws_lambda_permission" "allow_sqs_request_smart" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_smart.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_smart_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_smart" {
  event_source_arn = var.sqs_cordinator_smart_arn
  function_name    = aws_lambda_function.orchestrator_smart.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_smart]
}

resource "aws_lambda_permission" "allow_sqs_request_bambi" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_bambi.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_bambi_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_bambi" {
  event_source_arn = var.sqs_cordinator_bambi_arn
  function_name    = aws_lambda_function.orchestrator_bambi.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_bambi]
}

resource "aws_lambda_permission" "allow_sqs_request_workaworka" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orchestrator_workaworka.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_workaworka_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_workaworka" {
  event_source_arn = var.sqs_cordinator_workaworka_arn
  function_name    = aws_lambda_function.orchestrator_workaworka.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.orchestrator_workaworka]
}

#here seek green posts behaves like coordinator 
resource "aws_lambda_permission" "allow_sqs_request_green" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_green_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_green_arn
}
#here seek green posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_green" {
  event_source_arn = var.sqs_cordinator_green_arn
  function_name    = aws_lambda_function.seek_green_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_green_posts]
}

#here seek ash posts behaves like coordinator 
resource "aws_lambda_permission" "allow_sqs_request_ash" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_ash_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_ash_arn
}
#here seek ash posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_ash" {
  event_source_arn = var.sqs_cordinator_ash_arn
  function_name    = aws_lambda_function.seek_ash_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_ash_posts]
}

resource "aws_lambda_permission" "allow_sqs_request_brez" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_brez_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_brez_arn
}
#here seek brez posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_brez" {
  event_source_arn = var.sqs_cordinator_brez_arn
  function_name    = aws_lambda_function.seek_brez_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_brez_posts]
}

resource "aws_lambda_permission" "allow_sqs_request_recruit" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_recruit_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_recruit_arn
}
#here seek recruit posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_recruit" {
  event_source_arn = var.sqs_cordinator_recruit_arn
  function_name    = aws_lambda_function.seek_recruit_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_recruit_posts]
}

resource "aws_lambda_permission" "allow_sqs_request_tailor" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_tailor_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_tailor_arn
}
#here seek tailor posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_tailor" {
  event_source_arn = var.sqs_cordinator_tailor_arn
  function_name    = aws_lambda_function.seek_tailor_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_tailor_posts]
}

resource "aws_lambda_permission" "allow_sqs_request_rip" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_rip_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_rip_arn
}
#here seek rip posts behaves like coordinator 

resource "aws_lambda_event_source_mapping" "processor_trigger_rip" {
  event_source_arn = var.sqs_cordinator_rip_arn
  function_name    = aws_lambda_function.seek_rip_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_rip_posts]
}

resource "aws_lambda_event_source_mapping" "processor_trigger_pin" {
  event_source_arn = var.sqs_cordinator_pin_arn
  function_name    = aws_lambda_function.seek_pin_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_pin_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_pin" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_pin_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_pin_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_zoho" {
  event_source_arn = var.sqs_cordinator_zoho_arn
  function_name    = aws_lambda_function.seek_zoho_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_zoho_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_zoho" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_zoho_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_zoho_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_jazz" {
  event_source_arn = var.sqs_cordinator_jazz_arn
  function_name    = aws_lambda_function.seek_jazz_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_jazz_posts]
}

resource "aws_lambda_event_source_mapping" "processor_trigger_dov" {
  event_source_arn = var.sqs_cordinator_dov_arn
  function_name    = aws_lambda_function.seek_dov_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_dov_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_dov" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_dov_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_dov_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_gem" {
  event_source_arn = var.sqs_cordinator_gem_arn
  function_name    = aws_lambda_function.seek_gem_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_gem_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_gem" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_gem_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_gem_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_home" {
  event_source_arn = var.sqs_cordinator_home_arn
  function_name    = aws_lambda_function.seek_home_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_home_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_home" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_home_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_home_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_vite" {
  event_source_arn = var.sqs_cordinator_vite_arn
  function_name    = aws_lambda_function.seek_vite_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_vite_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_vite" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_vite_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_vite_arn
}


resource "aws_lambda_event_source_mapping" "processor_trigger_pers" {
  event_source_arn = var.sqs_cordinator_pers_arn
  function_name    = aws_lambda_function.seek_pers_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_pers_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_pers" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_pers_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_pers_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_kek" {
  event_source_arn = var.sqs_cordinator_kek_arn
  function_name    = aws_lambda_function.seek_kek_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_kek_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_kek" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_kek_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_kek_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_hrm" {
  event_source_arn = var.sqs_cordinator_hrm_arn
  function_name    = aws_lambda_function.seek_hrm_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_hrm_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_hrm" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_hrm_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_hrm_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_sf" {
  event_source_arn = var.sqs_cordinator_sf_arn
  function_name    = aws_lambda_function.seek_sf_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_sf_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_sf" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_sf_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_sf_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_mana" {
  event_source_arn = var.sqs_cordinator_mana_arn
  function_name    = aws_lambda_function.seek_mana_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_mana_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_mana" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_mana_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_mana_arn
}

resource "aws_lambda_event_source_mapping" "processor_trigger_cvlib" {
  event_source_arn = var.sqs_cordinator_cvlib_arn
  function_name    = aws_lambda_function.seek_cvlib_posts.arn
  batch_size       = 10
  enabled          = var.polling_enabled
  depends_on = [aws_lambda_function.seek_cvlib_posts]
}
resource "aws_lambda_permission" "allow_sqs_request_cvlib" {
  statement_id  = "AllowExecutionFromSqs"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.seek_cvlib_posts.function_name
  principal     = "sqs.amazonaws.com"
  source_arn    = var.sqs_cordinator_cvlib_arn
}