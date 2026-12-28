variable bucket_reader_role_name {
    description = "value"
    type =string
}

variable bucket_reader_main_arn {
     description = "value"
    type =string
}


variable spoke_accounts {
    description = "value"
    type = list(string)
}

variable hub_account{
    type = string
}

variable s3_source_bucket_arn {
    type = string
}

variable s3_file_bucket_arn{
    type = string
    description = "the s3 bucket"
}

variable s3_output_bucket_arn{
    type = string
    description = "ok"
}

variable  s3_backfill_bucket_arn{
    type = string
    description = "v"
}
               

variable file_pool_table {
    type = string 
} 
variable account_pool_table{
    type = string 
}

variable file_pool_table_ash{
    type = string
}

variable file_pool_table_green{
    type = string
}
variable file_pool_table_deed {
    type = string 
} 
variable account_pool_table_deed{
    type = string 
}
variable account_pool_table_work{
    type = string 
}

variable account_pool_table_icim{
    type = string 
}

variable account_pool_table_adzu{
    type = string 
}

variable account_pool_table_cvlib{
    type = string 
}


variable sqs_coordinator_arn {
    type = string
}

variable sqs_coordinator_arn_deed {
    type = string
}

variable sqs_deadletter_arn {
    type = string
}

variable sqs_coordinator_arn_work {
    type = string
}

variable sqs_coordinator_arn_lev {
    type = string
}

variable sqs_coordinator_arn_orac {
    type = string
}

variable sqs_coordinator_arn_smart {
    type = string
}

variable sqs_coordinator_arn_bambi {
    type = string
}

variable sqs_coordinator_arn_workaworka {
    type = string
}

variable sqs_coordinator_arn_green {
    type = string 
}

variable sqs_coordinator_arn_ash {
    type = string
}

variable sqs_coordinator_arn_brez {
    type = string
}

variable sqs_coordinator_arn_recruit {
    type = string
}

variable sqs_coordinator_arn_tailor {
    type = string
}

variable sqs_coordinator_arn_rip {
    type = string
}

variable sqs_coordinator_arn_pin {
    type = string
}

variable sqs_coordinator_arn_zoho {
    type = string
}

variable sqs_coordinator_arn_jazz {
    type = string
}

variable sqs_coordinator_arn_dov {
    type = string
}

variable sqs_coordinator_arn_vite {
    type = string
}

variable sqs_coordinator_arn_gem {
    type = string
}

variable sqs_coordinator_arn_home {
    type = string
}

variable sqs_coordinator_arn_pers {
    type = string
}

variable sqs_coordinator_arn_kek {
    type = string
}

variable sqs_coordinator_arn_hrm {
    type = string
}

variable sqs_coordinator_arn_mana {
    type = string
}

variable sqs_coordinator_arn_sf {
    type = string
}
variable sqs_coordinator_arn_reed {
    type = string
}




variable s3_output_bucket_ash_cache_arn {
    type =string
}

variable s3_output_bucket_ash_store_arn {
    type = string
}
variable s3_output_bucket_deed_cache_arn {
    type =string
}

variable s3_output_bucket_deed_store_arn {
    type = string
}

variable s3_output_bucket_green_cache_arn {
    type =string
}

variable s3_output_bucket_green_store_arn {
    type = string
}

variable s3_output_bucket_work_cache_arn {
    type =string
}

variable s3_output_bucket_work_store_arn {
    type = string
}

#  variable account_pool_table_stream_arn{
#     type = string
#  }

 variable account_pool_table_lev{
    type = string
 }

 variable account_pool_table_stream_lev_arn {
    type = string
 }

 variable s3_output_bucket_lev_cache_arn {
    type = string
 }

 variable s3_output_bucket_lev_store_arn{
    type = string
 }


 variable account_pool_table_orac{
    type = string
 }

  variable account_pool_table_smart{
    type = string
 }

variable account_pool_table_bambi{
    type = string
 }

variable account_pool_table_workaworka{
    type = string
 }

variable account_pool_table_total{
    type = string
 }

variable s3_output_bucket_orac_cache_arn {
    type = string
 }

 variable s3_output_bucket_orac_store_arn{
    type = string
 }

 variable s3_output_bucket_smart_cache_arn {
    type = string
 }

 variable s3_output_bucket_smart_store_arn{
    type = string
 }

 variable s3_output_bucket_bambi_cache_arn {
    type = string
 }

 variable s3_output_bucket_bambi_store_arn{
    type = string
 }

variable s3_output_bucket_workaworka_cache_arn {
    type = string
 }

 
 variable s3_output_bucket_workaworka_store_arn{
    type = string
 }

 variable s3_output_bucket_brez_cache_arn {
    type = string
 }

 
 variable s3_output_bucket_brez_store_arn{
    type = string
 }

  variable s3_output_bucket_recruit_cache_arn {
    type = string
 }

 
 variable s3_output_bucket_recruit_store_arn{
    type = string
 }

variable s3_output_bucket_tailor_cache_arn {
    type = string
}

 
 variable s3_output_bucket_tailor_store_arn{
    type = string
 }

 variable s3_output_bucket_rip_cache_arn {
    type = string
}

 
 variable s3_output_bucket_rip_store_arn{
    type = string
 }

 variable s3_output_bucket_pin_cache_arn {
    type = string
}

 
 variable s3_output_bucket_pin_store_arn{
    type = string
 }

  variable s3_output_bucket_zoho_cache_arn {
    type = string
}

 
 variable s3_output_bucket_zoho_store_arn{
    type = string
 }

   variable s3_output_bucket_jazz_cache_arn {
    type = string
}

 
 variable s3_output_bucket_jazz_store_arn{
    type = string
 }

variable s3_output_bucket_dov_cache_arn {
    type = string
}

 
 variable s3_output_bucket_dov_store_arn{
    type = string
 }

 variable s3_output_bucket_vite_cache_arn {
    type = string
}

 
 variable s3_output_bucket_vite_store_arn{
    type = string
 }

  variable s3_output_bucket_gem_cache_arn {
    type = string
}

 
 variable s3_output_bucket_gem_store_arn{
    type = string
 }

   variable s3_output_bucket_home_cache_arn {
    type = string
}

 
 variable s3_output_bucket_home_store_arn{
    type = string
 }

variable s3_output_bucket_pers_cache_arn {
    type = string
}

 
 variable s3_output_bucket_pers_store_arn{
    type = string
 }


variable s3_output_bucket_kek_cache_arn {
    type = string
}

 
 variable s3_output_bucket_kek_store_arn{
    type = string
 }

 variable s3_output_bucket_mana_cache_arn {
    type = string
}

 
 variable s3_output_bucket_mana_store_arn{
    type = string
 }

  variable s3_output_bucket_sf_cache_arn {
    type = string
}

 
 variable s3_output_bucket_sf_store_arn{
    type = string
 }

  variable s3_output_bucket_hrm_cache_arn {
    type = string
}

 
 variable s3_output_bucket_hrm_store_arn{
    type = string
 }


variable s3_output_bucket_icim_cache_arn {
    type = string
}

 
 variable s3_output_bucket_icim_store_arn{
    type = string
 }

 variable s3_output_bucket_cvlib_cache_arn {
    type = string
}

 
 variable s3_output_bucket_cvlib_store_arn{
    type = string
 }

variable s3_output_bucket_adzu_cache_arn {
    type = string
}

 
 variable s3_output_bucket_adzu_store_arn{
    type = string
 }

 variable s3_output_bucket_reed_cache_arn {
    type = string
}

 
 variable s3_output_bucket_reed_store_arn{
    type = string
 }

  variable s3_output_bucket_total_cache_arn {
    type = string
}

 
 variable s3_output_bucket_total_store_arn{
    type = string
 }