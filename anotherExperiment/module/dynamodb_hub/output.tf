output "filepool_table_name" {
  value       = aws_dynamodb_table.filepool.name
}

output "accountpool_table_name" {
  value       = aws_dynamodb_table.accountpool.name
  
}



output "filepooldeed_table_name" {
  value       = aws_dynamodb_table.filepool_deed.name
}

output "accountpooldeed_table_name" {
  value       = aws_dynamodb_table.accountpool_deed.name
  
}


output "filepoolash_table_name" {
  value       = aws_dynamodb_table.filepool_ash.name
}

output "filepoolgreen_table_name" {
  value       = aws_dynamodb_table.filepool_green.name
}



output "accountpoolwork_table_name"{
  value = aws_dynamodb_table.accountpoolwork.name
}


output "accountpoolwork_table_arn" {
  value = aws_dynamodb_table.accountpoolwork.arn
}

# output "accountpoolwork_stream_arn" {
  
#   value       = aws_dynamodb_table.accountpoolwork.stream_arn
# }



output "accountpoollev_table_name"{
  value = aws_dynamodb_table.accountpoollev.name
}


output "accountpoollev_table_arn" {
  value = aws_dynamodb_table.accountpoollev.arn
}

output "accountpool_stream_lev_arn" {
  
  value       = aws_dynamodb_table.accountpoollev.stream_arn
}


output "accountpoolorac_table_name"{
  value = aws_dynamodb_table.accountpoolorac.name
}


output "accountpoolorac_table_arn" {
  value = aws_dynamodb_table.accountpoolorac.arn
}

output "accountpoolsmart_table_name"{
  value = aws_dynamodb_table.accountpoolsmart.name
}


output "accountpoolsmart_table_arn" {
  value = aws_dynamodb_table.accountpoolsmart.arn
}

output "accountpoolbambi_table_name"{
  value = aws_dynamodb_table.accountpoolbambi.name
}


output "accountpoolbambi_table_arn" {
  value = aws_dynamodb_table.accountpoolbambi.arn
}

output "accountpoolworkaworka_table_name"{
  value = aws_dynamodb_table.accountpoolworkaworka.name
}


output "accountpoolworkaworka_table_arn" {
  value = aws_dynamodb_table.accountpoolworkaworka.arn
}

output "accountpoolicim_table_name"{
  value = aws_dynamodb_table.accountpoolicim.name
}


output "accountpoolicim_table_arn" {
  value = aws_dynamodb_table.accountpoolicim.arn
}

output "accountpooladzu_table_name"{
  value = aws_dynamodb_table.accountpooladzu.name
}


output "accountpooladzu_table_arn" {
  value = aws_dynamodb_table.accountpooladzu.arn
}

output "accountpoolcvlib_table_name"{
  value = aws_dynamodb_table.accountpoolcvlib.name
}


output "accountpoolcvlib_table_arn" {
  value = aws_dynamodb_table.accountpoolcvlib.arn
}

output "accountpooltotal_table_name"{
  value = aws_dynamodb_table.accountpooltotal.name
}


output "accountpooltotal_table_arn" {
  value = aws_dynamodb_table.accountpooltotal.arn
}