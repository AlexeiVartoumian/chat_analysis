{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Sid": "Statement1",
            "Effect": "Allow",
            "Action": [
                "s3:ListBucket",
                "s3:GetObject",
                "s3:PutObject"
            ],
            "Resource": [
                
                "${s3_output_bucket_adzu_store_arn}",
                "${s3_output_bucket_adzu_store_arn}/*",
                "${s3_output_bucket_adzu_cache_arn}",
                "${s3_output_bucket_adzu_cache_arn}/*",
                "${s3_output_bucket_cvlib_store_arn}",
                "${s3_output_bucket_cvlib_store_arn}/*",
                "${s3_output_bucket_cvlib_cache_arn}",
                "${s3_output_bucket_cvlib_cache_arn}/*",
                "${s3_output_bucket_reed_store_arn}",
                "${s3_output_bucket_reed_store_arn}/*",
                "${s3_output_bucket_reed_cache_arn}",
                "${s3_output_bucket_reed_cache_arn}/*",
                "${s3_output_bucket_total_store_arn}",
                "${s3_output_bucket_total_store_arn}/*",
                "${s3_output_bucket_total_cache_arn}",
                "${s3_output_bucket_total_cache_arn}/*"         
            ]
        }
    ]
}