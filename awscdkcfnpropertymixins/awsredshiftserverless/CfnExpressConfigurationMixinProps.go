package awsredshiftserverless


// Properties for CfnExpressConfigurationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   const cfnExpressConfigurationMixinProps: redshiftserverless.CfnExpressConfigurationMixinProps = {
//     configParameters: [{
//       parameterKey: 'parameterKey',
//       parameterValue: 'parameterValue',
//     }],
//     loggingConfiguration: {
//       logDestinationType: 'logDestinationType',
//       logExports: ['logExports'],
//       s3TableAction: 's3TableAction',
//       s3TableGranularity: 's3TableGranularity',
//       s3TableKmsKeyId: 's3TableKmsKeyId',
//       s3TableNames: ['s3TableNames'],
//       s3TablePublishStatus: {
//         enabledAll: false,
//         lastIngestionTimes: {
//           lastIngestionTimesKey: 'lastIngestionTimes',
//         },
//         s3TableNamespace: 's3TableNamespace',
//         s3Tables: ['s3Tables'],
//       },
//     },
//     maxCapacity: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-expressconfiguration.html
//
type CfnExpressConfigurationMixinProps struct {
	// An array of parameters to set for advanced control over a database.
	//
	// The options are auto_mv, datestyle, enable_case_sensitive_identifier, enable_large_strings_opt_in, enable_user_activity_logging, query_group, search_path, use_fips_ssl, and the query monitoring metrics max_io_skew, max_join_row_count, max_nested_loop_join_row_count, max_query_blocks_read, max_query_execution_time, max_query_queue_time, max_query_temp_blocks_to_disk, max_return_row_count, and max_scan_row_count. Parameters you haven't set are returned with their default values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-expressconfiguration.html#cfn-redshiftserverless-expressconfiguration-configparameters
	//
	ConfigParameters interface{} `field:"optional" json:"configParameters" yaml:"configParameters"`
	// The logging configuration for the express configuration, including Amazon S3 Tables system-table log publishing.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-expressconfiguration.html#cfn-redshiftserverless-expressconfiguration-loggingconfiguration
	//
	LoggingConfiguration interface{} `field:"optional" json:"loggingConfiguration" yaml:"loggingConfiguration"`
	// The maximum data-warehouse capacity Amazon Redshift Serverless uses to serve queries, in Redshift Processing Units (RPUs).
	//
	// To remove a previously set maximum capacity, specify -1. Not returned when no maximum capacity is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-expressconfiguration.html#cfn-redshiftserverless-expressconfiguration-maxcapacity
	//
	MaxCapacity *float64 `field:"optional" json:"maxCapacity" yaml:"maxCapacity"`
}

