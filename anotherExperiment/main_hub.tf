module "sqs_hub"{
    source = "./module/sqs_hub"

    providers = {
        aws = aws.hub
    }
   
}
module dynamodb_hub {
    source = "./module/dynamodb_hub"
    providers = {
      aws = aws.hub
    }
}

module "iam_hub"{
    source = "./module/iam_hub"
    spoke_accounts = var.spoke_accounts
}

module "s3" {
    source = "./module/s3_hub"
    s3_bucket_name_file = "file-store"
    s3_bucket_name_output = "output-store"
    s3_bucket_name_source = "source-store"

    providers = {
      aws = aws.hub
    }
}

module "lambda_hub"{
    source = "./module/lambda_hub"

    polling_enabled = var.polling_enabled
    sqs_coordinator_arn = module.sqs_hub.coordinator_sqs_queue_arn  
    sqs_cordinator_deed_arn = module.sqs_hub.coordinator_deed_sqs_queue_arn
    sqs_coordinator_work_arn = module.sqs_hub.coordinator_work_sqs_queue_arn
    sqs_coordinator_orac_id = module.sqs_hub.coordinator_orac_sqs_queue_id
    sqs_cordinator_orac_arn = module.sqs_hub.coordinator_orac_sqs_queue_arn
    sqs_cordinator_smart_arn = module.sqs_hub.coordinator_smart_sqs_queue_arn
    sqs_coordinator_smart_sqs_queue_id = module.sqs_hub.coordinator_smart_sqs_queue_id
    sqs_cordinator_bambi_arn = module.sqs_hub.coordinator_bambi_sqs_queue_arn
    sqs_coordinator_bambi_sqs_queue_id = module.sqs_hub.coordinator_bambi_sqs_queue_id
    sqs_cordinator_workaworka_arn = module.sqs_hub.coordinator_workaworka_sqs_queue_arn
    sqs_coordinator_workaworka_sqs_queue_id = module.sqs_hub.coordinator_workaworka_sqs_queue_id
    sqs_cordinator_green_arn = module.sqs_hub.coordinator_green_sqs_queue_arn
    sqs_coordinator_green_sqs_queue_id = module.sqs_hub.coordinator_green_sqs_queue_id
    sqs_cordinator_ash_arn = module.sqs_hub.coordinator_ash_sqs_queue_arn
    sqs_coordinator_ash_sqs_queue_id = module.sqs_hub.coordinator_ash_sqs_queue_id
    sqs_cordinator_brez_arn = module.sqs_hub.coordinator_brez_sqs_queue_arn
    sqs_coordinator_brez_sqs_queue_id = module.sqs_hub.coordinator_brez_sqs_queue_id
    sqs_cordinator_recruit_arn = module.sqs_hub.coordinator_recruit_sqs_queue_arn
    sqs_coordinator_recruit_sqs_queue_id = module.sqs_hub.coordinator_recruit_sqs_queue_id
    sqs_cordinator_tailor_arn = module.sqs_hub.coordinator_tailor_sqs_queue_arn
    sqs_coordinator_tailor_sqs_queue_id = module.sqs_hub.coordinator_tailor_sqs_queue_id
    sqs_cordinator_pin_arn = module.sqs_hub.coordinator_pin_sqs_queue_arn
    sqs_coordinator_pin_sqs_queue_id = module.sqs_hub.coordinator_pin_sqs_queue_id
    sqs_cordinator_zoho_arn = module.sqs_hub.coordinator_zoho_sqs_queue_arn
    sqs_coordinator_zoho_sqs_queue_id = module.sqs_hub.coordinator_zoho_sqs_queue_id
    sqs_cordinator_jazz_arn = module.sqs_hub.coordinator_jazz_sqs_queue_arn
    sqs_coordinator_jazz_sqs_queue_id = module.sqs_hub.coordinator_jazz_sqs_queue_id
    sqs_cordinator_rip_arn = module.sqs_hub.coordinator_rip_sqs_queue_arn
    sqs_coordinator_rip_sqs_queue_id = module.sqs_hub.coordinator_rip_sqs_queue_id
    sqs_cordinator_dov_arn = module.sqs_hub.coordinator_dov_sqs_queue_arn
    sqs_coordinator_dov_sqs_queue_id = module.sqs_hub.coordinator_dov_sqs_queue_id
    sqs_cordinator_gem_arn = module.sqs_hub.coordinator_gem_sqs_queue_arn
    sqs_coordinator_gem_sqs_queue_id = module.sqs_hub.coordinator_gem_sqs_queue_id
    sqs_cordinator_vite_arn = module.sqs_hub.coordinator_vite_sqs_queue_arn
    sqs_coordinator_vite_sqs_queue_id = module.sqs_hub.coordinator_vite_sqs_queue_id
    sqs_cordinator_home_arn = module.sqs_hub.coordinator_home_sqs_queue_arn
    sqs_coordinator_home_sqs_queue_id = module.sqs_hub.coordinator_home_sqs_queue_id
    sqs_cordinator_pers_arn = module.sqs_hub.coordinator_pers_sqs_queue_arn

    sqs_cordinator_kek_arn = module.sqs_hub.coordinator_kek_sqs_queue_arn
    sqs_coordinator_pers_sqs_queue_id = module.sqs_hub.coordinator_pers_sqs_queue_id
    sqs_coordinator_kek_sqs_queue_id = module.sqs_hub.coordinator_kek_sqs_queue_id
    sqs_cordinator_hrm_arn = module.sqs_hub.coordinator_hrm_sqs_queue_arn
    sqs_coordinator_hrm_sqs_queue_id = module.sqs_hub.coordinator_hrm_sqs_queue_id
    sqs_cordinator_sf_arn = module.sqs_hub.coordinator_sf_sqs_queue_arn
    sqs_coordinator_sf_sqs_queue_id = module.sqs_hub.coordinator_sf_sqs_queue_id
    sqs_cordinator_mana_arn = module.sqs_hub.coordinator_mana_sqs_queue_arn
    sqs_coordinator_mana_sqs_queue_id = module.sqs_hub.coordinator_mana_sqs_queue_id

    sqs_cordinator_reed_arn = module.sqs_hub.coordinator_reed_sqs_queue_arn
    sqs_coordinator_reed_sqs_queue_id = module.sqs_hub.coordinator_reed_sqs_queue_id
    
    aws_iam_role_main_arn = module.iam_hub.aws_iam_role_main_arn
    account_pool_table =  module.dynamodb_hub.accountpool_table_name
    file_pool_table =  module.dynamodb_hub.filepool_table_name
    file_pool_table_deed = module.dynamodb_hub.filepooldeed_table_name
    account_pool_table_deed = module.dynamodb_hub.accountpooldeed_table_name
    coordinator_work_sqs_queue_id = module.sqs_hub.coordinator_work_sqs_queue_id  
    s3_output_bucket_work_store_name = module.s3.s3_bucket_output_work_store_name
    s3_output_bucket_orac_store_name = module.s3.s3_bucket_output_orac_store_name
    s3_output_bucket_smart_store_name = module.s3.s3_bucket_output_smart_store_name
    s3_output_bucket_bambi_store_name = module.s3.s3_bucket_output_bambi_store_name
    s3_output_bucket_workaworka_store_name = module.s3.s3_bucket_output_workaworka_store_name
    s3_output_bucket_green_cache_name = module.s3.s3_bucket_output_green_cache_name
    s3_output_bucket_ash_cache_name = module.s3.s3_bucket_output_ash_cache_name
    s3_output_bucket_brez_cache_name = module.s3.s3_bucket_output_brez_cache_name
    s3_output_bucket_brez_store_name = module.s3.s3_bucket_output_brez_store_name
    s3_output_bucket_recruit_cache_name = module.s3.s3_bucket_output_recruit_cache_name
    s3_output_bucket_recruit_store_name = module.s3.s3_bucket_output_recruit_store_name

    s3_output_bucket_tailor_cache_name = module.s3.s3_bucket_output_tailor_cache_name
    s3_output_bucket_tailor_store_name = module.s3.s3_bucket_output_tailor_store_name

    s3_output_bucket_rip_cache_name = module.s3.s3_bucket_output_rip_cache_name
    s3_output_bucket_rip_store_name = module.s3.s3_bucket_output_rip_store_name

    s3_output_bucket_pin_cache_name = module.s3.s3_bucket_output_pin_cache_name
    s3_output_bucket_pin_store_name = module.s3.s3_bucket_output_pin_store_name

    s3_output_bucket_zoho_cache_name = module.s3.s3_bucket_output_zoho_cache_name
    s3_output_bucket_zoho_store_name = module.s3.s3_bucket_output_zoho_store_name

    s3_output_bucket_jazz_cache_name = module.s3.s3_bucket_output_jazz_cache_name
    s3_output_bucket_jazz_store_name = module.s3.s3_bucket_output_jazz_store_name

    s3_output_bucket_dov_cache_name = module.s3.s3_bucket_output_dov_cache_name
    s3_output_bucket_dov_store_name = module.s3.s3_bucket_output_dov_store_name
    s3_output_bucket_gem_store_name = module.s3.s3_bucket_output_gem_store_name

    s3_output_bucket_gem_cache_name = module.s3.s3_bucket_output_gem_cache_name
    s3_output_bucket_vite_cache_name = module.s3.s3_bucket_output_vite_cache_name
    s3_output_bucket_vite_store_name = module.s3.s3_bucket_output_vite_store_name

    s3_output_bucket_home_cache_name = module.s3.s3_bucket_output_home_cache_name
    s3_output_bucket_home_store_name = module.s3.s3_bucket_output_home_store_name

    s3_output_bucket_pers_cache_name = module.s3.s3_bucket_output_pers_cache_name
    s3_output_bucket_pers_store_name = module.s3.s3_bucket_output_pers_store_name

    s3_output_bucket_kek_cache_name = module.s3.s3_bucket_output_kek_cache_name
    s3_output_bucket_kek_store_name = module.s3.s3_bucket_output_kek_store_name

    s3_output_bucket_hrm_cache_name = module.s3.s3_bucket_output_hrm_cache_name
    s3_output_bucket_hrm_store_name = module.s3.s3_bucket_output_hrm_store_name

    s3_output_bucket_sf_cache_name = module.s3.s3_bucket_output_sf_cache_name
    s3_output_bucket_sf_store_name = module.s3.s3_bucket_output_sf_store_name

    s3_output_bucket_mana_cache_name = module.s3.s3_bucket_output_mana_cache_name
    s3_output_bucket_mana_store_name = module.s3.s3_bucket_output_mana_store_name
    
    s3_output_bucket_reed_cache_name = module.s3.s3_bucket_output_reed_cache_name
    s3_output_bucket_reed_store_name = module.s3.s3_bucket_output_reed_store_name

 

    account_pool_table_work = module.dynamodb_hub.accountpoolwork_table_name
    account_pool_table_work_arn = module.dynamodb_hub.accountpoolwork_table_arn
    account_pool_table_orac_arn = module.dynamodb_hub.accountpoolorac_table_arn
    account_pool_table_smart_arn = module.dynamodb_hub.accountpoolsmart_table_arn
    account_pool_table_bambi_arn = module.dynamodb_hub.accountpoolbambi_table_arn
    account_pool_table_workaworka_arn = module.dynamodb_hub.accountpoolworkaworka_table_arn

    #account_pool_table_stream_arn = module.dynamodb_hub.accountpoolwork_stream_arn
    eventbridge_rule_arn = module.eventbridge_hub.file_created_rule_arn

    account_pool_table_lev = module.dynamodb_hub.accountpoollev_table_name

         providers = {
        aws = aws.hub
    }
}
module "iam_hub_attachments" {
    source = "./module/iam_hub_attachments"
    spoke_accounts = var.spoke_accounts
    hub_account = var.hub_account
    s3_source_bucket_arn = module.s3.s3_bucket_source_arn
    s3_file_bucket_arn = module.s3.s3_bucket_file_arn
    s3_output_bucket_arn = module.s3.s3_bucket_output_arn
    s3_backfill_bucket_arn = module.s3.s3_bucket_backfill_arn

    file_pool_table = module.dynamodb_hub.filepool_table_name
    file_pool_table_ash = module.dynamodb_hub.filepoolash_table_name
    file_pool_table_green = module.dynamodb_hub.filepoolgreen_table_name  
    file_pool_table_deed = module.dynamodb_hub.filepooldeed_table_name

    account_pool_table = module.dynamodb_hub.accountpool_table_name 
    bucket_reader_role_name= module.iam_hub.aws_iam_role_main_name
    bucket_reader_main_arn = module.iam_hub.aws_iam_role_main_arn
    sqs_coordinator_arn = module.sqs_hub.coordinator_sqs_queue_arn
    sqs_deadletter_arn = module.sqs_hub.deadletter_sqs_queue_arn
    sqs_coordinator_arn_deed = module.sqs_hub.coordinator_deed_sqs_queue_arn
    sqs_coordinator_arn_work = module.sqs_hub.coordinator_work_sqs_queue_arn

    sqs_coordinator_arn_lev = module.sqs_hub.coordinator_lev_sqs_queue_arn 

    sqs_coordinator_arn_orac = module.sqs_hub.coordinator_orac_sqs_queue_arn

    sqs_coordinator_arn_smart = module.sqs_hub.coordinator_smart_sqs_queue_arn

    sqs_coordinator_arn_bambi = module.sqs_hub.coordinator_bambi_sqs_queue_arn

    sqs_coordinator_arn_workaworka = module.sqs_hub.coordinator_workaworka_sqs_queue_arn
    
    sqs_coordinator_arn_green = module.sqs_hub.coordinator_green_sqs_queue_arn

    sqs_coordinator_arn_ash = module.sqs_hub.coordinator_ash_sqs_queue_arn

    sqs_coordinator_arn_brez = module.sqs_hub.coordinator_brez_sqs_queue_arn

    sqs_coordinator_arn_recruit = module.sqs_hub.coordinator_recruit_sqs_queue_arn

    sqs_coordinator_arn_tailor = module.sqs_hub.coordinator_tailor_sqs_queue_arn

    sqs_coordinator_arn_rip = module.sqs_hub.coordinator_rip_sqs_queue_arn

    sqs_coordinator_arn_pin = module.sqs_hub.coordinator_pin_sqs_queue_arn

    sqs_coordinator_arn_zoho = module.sqs_hub.coordinator_zoho_sqs_queue_arn

    sqs_coordinator_arn_jazz = module.sqs_hub.coordinator_jazz_sqs_queue_arn

    sqs_coordinator_arn_dov = module.sqs_hub.coordinator_dov_sqs_queue_arn

    sqs_coordinator_arn_vite = module.sqs_hub.coordinator_vite_sqs_queue_arn

    sqs_coordinator_arn_gem = module.sqs_hub.coordinator_gem_sqs_queue_arn

    sqs_coordinator_arn_home = module.sqs_hub.coordinator_home_sqs_queue_arn

    sqs_coordinator_arn_pers = module.sqs_hub.coordinator_pers_sqs_queue_arn

    sqs_coordinator_arn_kek = module.sqs_hub.coordinator_kek_sqs_queue_arn

    sqs_coordinator_arn_hrm = module.sqs_hub.coordinator_hrm_sqs_queue_arn

    sqs_coordinator_arn_mana = module.sqs_hub.coordinator_mana_sqs_queue_arn

    sqs_coordinator_arn_sf = module.sqs_hub.coordinator_sf_sqs_queue_arn

    sqs_coordinator_arn_reed = module.sqs_hub.coordinator_reed_sqs_queue_arn
    
    account_pool_table_deed = module.dynamodb_hub.accountpooldeed_table_name
    account_pool_table_work = module.dynamodb_hub.accountpoolwork_table_name
    #account_pool_table_stream_arn = module.dynamodb_hub.accountpoolwork_stream_arn

    
    account_pool_table_lev = module.dynamodb_hub.accountpoollev_table_name
    account_pool_table_stream_lev_arn = module.dynamodb_hub.accountpool_stream_lev_arn

    account_pool_table_orac = module.dynamodb_hub.accountpoolorac_table_name

    account_pool_table_smart = module.dynamodb_hub.accountpoolsmart_table_name

    account_pool_table_bambi = module.dynamodb_hub.accountpoolbambi_table_name

    account_pool_table_workaworka = module.dynamodb_hub.accountpoolworkaworka_table_name

    account_pool_table_icim = module.dynamodb_hub.accountpoolicim_table_name

    account_pool_table_adzu = module.dynamodb_hub.accountpooladzu_table_name

    account_pool_table_cvlib = module.dynamodb_hub.accountpoolcvlib_table_name

    account_pool_table_total = module.dynamodb_hub.accountpooltotal_table_name

    
    s3_output_bucket_ash_cache_arn = module.s3.s3_bucket_output_ash_cache_arn
    s3_output_bucket_ash_store_arn = module.s3.s3_bucket_output_ash_store_arn

    s3_output_bucket_deed_cache_arn = module.s3.s3_bucket_output_deed_cache_arn
    s3_output_bucket_deed_store_arn = module.s3.s3_bucket_output_deed_store_arn

    s3_output_bucket_green_cache_arn = module.s3.s3_bucket_output_green_cache_arn
    s3_output_bucket_green_store_arn = module.s3.s3_bucket_output_green_store_arn

    s3_output_bucket_work_cache_arn = module.s3.s3_bucket_output_work_cache_arn
    s3_output_bucket_work_store_arn = module.s3.s3_bucket_output_work_store_arn

    s3_output_bucket_lev_cache_arn = module.s3.s3_bucket_output_lev_cache_arn
    s3_output_bucket_lev_store_arn = module.s3.s3_bucket_output_lev_store_arn

    s3_output_bucket_orac_cache_arn = module.s3.s3_bucket_output_orac_cache_arn
    s3_output_bucket_orac_store_arn = module.s3.s3_bucket_output_orac_store_arn

    s3_output_bucket_smart_cache_arn = module.s3.s3_bucket_output_smart_cache_arn
    s3_output_bucket_smart_store_arn = module.s3.s3_bucket_output_smart_store_arn

    s3_output_bucket_bambi_cache_arn = module.s3.s3_bucket_output_bambi_cache_arn
    s3_output_bucket_bambi_store_arn = module.s3.s3_bucket_output_bambi_store_arn

    s3_output_bucket_workaworka_cache_arn = module.s3.s3_bucket_output_workaworka_cache_arn
    s3_output_bucket_workaworka_store_arn = module.s3.s3_bucket_output_workaworka_store_arn

    s3_output_bucket_brez_cache_arn = module.s3.s3_bucket_output_brez_cache_arn
    s3_output_bucket_brez_store_arn = module.s3.s3_bucket_output_brez_store_arn

    s3_output_bucket_recruit_cache_arn = module.s3.s3_bucket_output_recruit_cache_arn
    s3_output_bucket_recruit_store_arn = module.s3.s3_bucket_output_recruit_store_arn

    s3_output_bucket_tailor_cache_arn = module.s3.s3_bucket_output_tailor_cache_arn
    s3_output_bucket_tailor_store_arn = module.s3.s3_bucket_output_tailor_store_arn

    s3_output_bucket_rip_cache_arn = module.s3.s3_bucket_output_rip_cache_arn
    s3_output_bucket_rip_store_arn = module.s3.s3_bucket_output_rip_store_arn

    s3_output_bucket_pin_cache_arn = module.s3.s3_bucket_output_pin_cache_arn
    s3_output_bucket_pin_store_arn = module.s3.s3_bucket_output_pin_store_arn

    s3_output_bucket_zoho_cache_arn = module.s3.s3_bucket_output_zoho_cache_arn
    s3_output_bucket_zoho_store_arn = module.s3.s3_bucket_output_zoho_store_arn

    s3_output_bucket_jazz_cache_arn = module.s3.s3_bucket_output_jazz_cache_arn
    s3_output_bucket_jazz_store_arn = module.s3.s3_bucket_output_jazz_store_arn

    s3_output_bucket_dov_cache_arn = module.s3.s3_bucket_output_dov_cache_arn
    s3_output_bucket_dov_store_arn = module.s3.s3_bucket_output_dov_store_arn

    s3_output_bucket_vite_cache_arn = module.s3.s3_bucket_output_vite_cache_arn
    s3_output_bucket_vite_store_arn = module.s3.s3_bucket_output_vite_store_arn

    s3_output_bucket_gem_cache_arn = module.s3.s3_bucket_output_gem_cache_arn
    s3_output_bucket_gem_store_arn = module.s3.s3_bucket_output_gem_store_arn

    s3_output_bucket_home_cache_arn = module.s3.s3_bucket_output_home_cache_arn
    s3_output_bucket_home_store_arn = module.s3.s3_bucket_output_home_store_arn

    s3_output_bucket_pers_cache_arn = module.s3.s3_bucket_output_pers_cache_arn
    s3_output_bucket_pers_store_arn = module.s3.s3_bucket_output_pers_store_arn

    s3_output_bucket_kek_cache_arn = module.s3.s3_bucket_output_kek_cache_arn
    s3_output_bucket_kek_store_arn = module.s3.s3_bucket_output_kek_store_arn

    s3_output_bucket_hrm_cache_arn = module.s3.s3_bucket_output_hrm_cache_arn
    s3_output_bucket_hrm_store_arn = module.s3.s3_bucket_output_hrm_store_arn

    s3_output_bucket_mana_cache_arn = module.s3.s3_bucket_output_mana_cache_arn
    s3_output_bucket_mana_store_arn = module.s3.s3_bucket_output_mana_store_arn

    s3_output_bucket_sf_cache_arn = module.s3.s3_bucket_output_sf_cache_arn
    s3_output_bucket_sf_store_arn = module.s3.s3_bucket_output_sf_store_arn

    s3_output_bucket_icim_cache_arn = module.s3.s3_bucket_output_icim_cache_arn
    s3_output_bucket_icim_store_arn = module.s3.s3_bucket_output_icim_store_arn

    s3_output_bucket_cvlib_cache_arn = module.s3.s3_bucket_output_cvlib_cache_arn
    s3_output_bucket_cvlib_store_arn = module.s3.s3_bucket_output_cvlib_store_arn

    s3_output_bucket_adzu_cache_arn = module.s3.s3_bucket_output_adzu_cache_arn
    s3_output_bucket_adzu_store_arn = module.s3.s3_bucket_output_adzu_store_arn

    s3_output_bucket_total_cache_arn = module.s3.s3_bucket_output_total_cache_arn
    s3_output_bucket_total_store_arn = module.s3.s3_bucket_output_total_store_arn

    s3_output_bucket_reed_cache_arn = module.s3.s3_bucket_output_reed_cache_arn
    s3_output_bucket_reed_store_arn = module.s3.s3_bucket_output_reed_store_arn

    providers = {
        aws = aws.hub
    }
    depends_on = [module.iam_hub]
}

module "fargate_hub"{
    source = "./module/fargate_hub"
    iam_role_main_arn = module.iam_hub.aws_iam_role_main_arn
    spoke_accounts = var.spoke_accounts
    # s3_source_name = module.s3.s3_bucket_source_name
    # s3_filestore_name = module.s3.s3_bucket_file_name

     providers = {
        aws = aws.hub
    }
}

module "ec2_hub"{
    source = "./module/ec2_hub"
    scroller_profile = module.iam_hub.aws_iam_role_scroller_profile
    ami_id = var.ami_id
    keys = var.keys
}

module "eventbridge_hub"{
    source = "./module/eventbridge_hub"
    #bucket_work_id = module.s3.s3_bucket_output_work_store_id
    lambda_work_arn = module.lambda_hub.lambda_work_arn

}