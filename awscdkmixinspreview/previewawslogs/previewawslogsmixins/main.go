package previewawslogsmixins

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogs",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogs)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "toDestination", GoMethod: "ToDestination"},
			_jsii_.MemberMethod{JsiiMethod: "toFirehose", GoMethod: "ToFirehose"},
			_jsii_.MemberMethod{JsiiMethod: "toLogGroup", GoMethod: "ToLogGroup"},
			_jsii_.MemberMethod{JsiiMethod: "toS3", GoMethod: "ToS3"},
		},
		func() interface{} {
			return &jsiiProxy_CfnLogGroupInsightsQueryLogs{}
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsDestProps",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsDestProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsFirehoseProps",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsFirehoseProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsLogGroupProps",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsLogGroupProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsOutputFormat)(nil)).Elem(),
		nil, // no members
		func() interface{} {
			return &jsiiProxy_CfnLogGroupInsightsQueryLogsOutputFormat{}
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat.Firehose",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsOutputFormat_Firehose)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnLogGroupInsightsQueryLogsOutputFormat_Firehose_PLAIN,
			"JSON": CfnLogGroupInsightsQueryLogsOutputFormat_Firehose_JSON,
			"RAW": CfnLogGroupInsightsQueryLogsOutputFormat_Firehose_RAW,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat.LogGroup",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsOutputFormat_LogGroup)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnLogGroupInsightsQueryLogsOutputFormat_LogGroup_PLAIN,
			"JSON": CfnLogGroupInsightsQueryLogsOutputFormat_LogGroup_JSON,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat.S3",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsOutputFormat_S3)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnLogGroupInsightsQueryLogsOutputFormat_S3_PLAIN,
			"JSON": CfnLogGroupInsightsQueryLogsOutputFormat_S3_JSON,
			"W3C": CfnLogGroupInsightsQueryLogsOutputFormat_S3_W3C,
			"PARQUET": CfnLogGroupInsightsQueryLogsOutputFormat_S3_PARQUET,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsRecordFields",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsRecordFields)(nil)).Elem(),
		map[string]interface{}{
			"TIMESTAMP": CfnLogGroupInsightsQueryLogsRecordFields_TIMESTAMP,
			"CREATE_TIME": CfnLogGroupInsightsQueryLogsRecordFields_CREATE_TIME,
			"QUERY_LANGUAGE": CfnLogGroupInsightsQueryLogsRecordFields_QUERY_LANGUAGE,
			"RESOURCE_ARN": CfnLogGroupInsightsQueryLogsRecordFields_RESOURCE_ARN,
			"EVENT_TIMESTAMP": CfnLogGroupInsightsQueryLogsRecordFields_EVENT_TIMESTAMP,
			"LOG_TYPE": CfnLogGroupInsightsQueryLogsRecordFields_LOG_TYPE,
			"QUERY_ID": CfnLogGroupInsightsQueryLogsRecordFields_QUERY_ID,
			"ACCOUNT_ID": CfnLogGroupInsightsQueryLogsRecordFields_ACCOUNT_ID,
			"PRINCIPAL_ARN": CfnLogGroupInsightsQueryLogsRecordFields_PRINCIPAL_ARN,
			"STATUS": CfnLogGroupInsightsQueryLogsRecordFields_STATUS,
			"BYTES_SCANNED": CfnLogGroupInsightsQueryLogsRecordFields_BYTES_SCANNED,
			"RECORDS_SCANNED": CfnLogGroupInsightsQueryLogsRecordFields_RECORDS_SCANNED,
			"RECORDS_MATCHED": CfnLogGroupInsightsQueryLogsRecordFields_RECORDS_MATCHED,
			"ESTIMATED_BYTES_SKIPPED": CfnLogGroupInsightsQueryLogsRecordFields_ESTIMATED_BYTES_SKIPPED,
			"ESTIMATED_RECORDS_SKIPPED": CfnLogGroupInsightsQueryLogsRecordFields_ESTIMATED_RECORDS_SKIPPED,
			"QUERY_DURATION_MS": CfnLogGroupInsightsQueryLogsRecordFields_QUERY_DURATION_MS,
			"START_TIME": CfnLogGroupInsightsQueryLogsRecordFields_START_TIME,
			"END_TIME": CfnLogGroupInsightsQueryLogsRecordFields_END_TIME,
			"LOG_GROUP_NAMES": CfnLogGroupInsightsQueryLogsRecordFields_LOG_GROUP_NAMES,
			"LOG_GROUP_COUNT": CfnLogGroupInsightsQueryLogsRecordFields_LOG_GROUP_COUNT,
			"QUERY_TEXT": CfnLogGroupInsightsQueryLogsRecordFields_QUERY_TEXT,
			"ERROR_MESSAGE": CfnLogGroupInsightsQueryLogsRecordFields_ERROR_MESSAGE,
			"CLIENT_INFO": CfnLogGroupInsightsQueryLogsRecordFields_CLIENT_INFO,
			"QUERY_SOURCE": CfnLogGroupInsightsQueryLogsRecordFields_QUERY_SOURCE,
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsS3Props",
		reflect.TypeOf((*CfnLogGroupInsightsQueryLogsS3Props)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupLogsMixin",
		reflect.TypeOf((*CfnLogGroupLogsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "logDelivery", GoGetter: "LogDelivery"},
			_jsii_.MemberProperty{JsiiProperty: "logType", GoGetter: "LogType"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnLogGroupLogsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
}
