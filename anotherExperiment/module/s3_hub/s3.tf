resource "aws_s3_bucket" "source_store" {
    bucket = "${local.s3_bucket_name_source}-${data.aws_caller_identity.current.account_id}"
}


resource "aws_s3_bucket" "file_store" {

    bucket = "${local.s3_bucket_name_file}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store" {

    bucket = "${local.s3_bucket_name_output}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "backfill_store" {

    bucket = "${local.s3_bucket_name_backfill}-${data.aws_caller_identity.current.account_id}"

}


resource "aws_s3_bucket" "output_store_ash_cache" {

    bucket = "${local.s3_bucket_name_output_ash_cache}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_ash_store" {

    bucket = "${local.s3_bucket_name_output_ash_store }-${data.aws_caller_identity.current.account_id}"

}


resource "aws_s3_bucket" "output_store_deed_cache" {

    bucket = "${local.s3_bucket_name_output_deed_cache}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_deed_store" {

    bucket = "${local.s3_bucket_name_output_deed_store }-${data.aws_caller_identity.current.account_id}"

}


resource "aws_s3_bucket" "output_store_green_cache" {

    bucket = "${local.s3_bucket_name_output_green_cache}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_green_store" {

    bucket = "${local.s3_bucket_name_output_green_store }-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_work_cache" {

    bucket = "${local.s3_bucket_name_output_work_cache}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_work_store" {

    bucket = "${local.s3_bucket_name_output_work_store }-${data.aws_caller_identity.current.account_id}"

}


resource "aws_s3_bucket" "output_store_lev_cache" {

    bucket = "${local.s3_bucket_name_output_lev_cache}-${data.aws_caller_identity.current.account_id}"

}

resource "aws_s3_bucket" "output_store_lev_store" {

    bucket = "${local.s3_bucket_name_output_lev_store }-${data.aws_caller_identity.current.account_id}"

}


resource "aws_s3_bucket" "output_store_orac_cache" {
    bucket = "${local.s3_bucket_name_output_orac_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_orac_store" {
    bucket = "${local.s3_bucket_name_output_orac_store }-${data.aws_caller_identity.current.account_id}"
}



resource "aws_s3_bucket" "output_store_smart_cache" {
    bucket = "${local.s3_bucket_name_output_smart_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_smart_store" {
    bucket = "${local.s3_bucket_name_output_smart_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_bambi_cache" {
    bucket = "${local.s3_bucket_name_output_bambi_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_bambi_store" {
    bucket = "${local.s3_bucket_name_output_bambi_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_workaworka_cache" {
    bucket = "${local.s3_bucket_name_output_workaworka_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_workaworka_store" {
    bucket = "${local.s3_bucket_name_output_workaworka_store }-${data.aws_caller_identity.current.account_id}"
}


resource "aws_s3_bucket" "output_store_brez_cache" {
    bucket = "${local.s3_bucket_name_output_brez_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_brez_store" {
    bucket = "${local.s3_bucket_name_output_brez_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_recruit_cache" {
    bucket = "${local.s3_bucket_name_output_recruit_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_recruit_store" {
    bucket = "${local.s3_bucket_name_output_recruit_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_rip_cache" {
    bucket = "${local.s3_bucket_name_output_rip_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_rip_store" {
    bucket = "${local.s3_bucket_name_output_rip_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_tailor_cache" {
    bucket = "${local.s3_bucket_name_output_tailor_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_tailor_store" {
    bucket = "${local.s3_bucket_name_output_tailor_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_pin_cache" {
    bucket = "${local.s3_bucket_name_output_pin_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_pin_store" {
    bucket = "${local.s3_bucket_name_output_pin_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_zoho_cache" {
    bucket = "${local.s3_bucket_name_output_zoho_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_zoho_store" {
    bucket = "${local.s3_bucket_name_output_zoho_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_jazz_cache" {
    bucket = "${local.s3_bucket_name_output_jazz_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_jazz_store" {
    bucket = "${local.s3_bucket_name_output_jazz_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_dov_cache" {
    bucket = "${local.s3_bucket_name_output_dov_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_dov_store" {
    bucket = "${local.s3_bucket_name_output_dov_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_gem_cache" {
    bucket = "${local.s3_bucket_name_output_gem_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_gem_store" {
    bucket = "${local.s3_bucket_name_output_gem_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_home_cache" {
    bucket = "${local.s3_bucket_name_output_home_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_home_store" {
    bucket = "${local.s3_bucket_name_output_home_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_pers_cache" {
    bucket = "${local.s3_bucket_name_output_pers_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_pers_store" {
    bucket = "${local.s3_bucket_name_output_pers_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_vite_cache" {
    bucket = "${local.s3_bucket_name_output_vite_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_vite_store" {
    bucket = "${local.s3_bucket_name_output_vite_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_kek_cache" {
    bucket = "${local.s3_bucket_name_output_kek_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_kek_store" {
    bucket = "${local.s3_bucket_name_output_kek_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_hrm_cache" {
    bucket = "${local.s3_bucket_name_output_hrm_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_hrm_store" {
    bucket = "${local.s3_bucket_name_output_hrm_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_sf_cache" {
    bucket = "${local.s3_bucket_name_output_sf_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_sf_store" {
    bucket = "${local.s3_bucket_name_output_sf_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_mana_cache" {
    bucket = "${local.s3_bucket_name_output_mana_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_mana_store" {
    bucket = "${local.s3_bucket_name_output_mana_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_icim_cache" {
    bucket = "${local.s3_bucket_name_output_icim_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_icim_store" {
    bucket = "${local.s3_bucket_name_output_icim_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_cvlib_cache" {
    bucket = "${local.s3_bucket_name_output_cvlib_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_cvlib_store" {
    bucket = "${local.s3_bucket_name_output_cvlib_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_adzu_cache" {
    bucket = "${local.s3_bucket_name_output_adzu_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_adzu_store" {
    bucket = "${local.s3_bucket_name_output_adzu_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_total_cache" {
    bucket = "${local.s3_bucket_name_output_total_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_total_store" {
    bucket = "${local.s3_bucket_name_output_total_store }-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_reed_cache" {
    bucket = "${local.s3_bucket_name_output_reed_cache}-${data.aws_caller_identity.current.account_id}"
}

resource "aws_s3_bucket" "output_store_reed_store" {
    bucket = "${local.s3_bucket_name_output_reed_store }-${data.aws_caller_identity.current.account_id}"
}