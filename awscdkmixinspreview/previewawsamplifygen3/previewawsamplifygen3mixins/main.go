package previewawsamplifygen3mixins

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogs",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogs)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "toDestination", GoMethod: "ToDestination"},
			_jsii_.MemberMethod{JsiiMethod: "toFirehose", GoMethod: "ToFirehose"},
			_jsii_.MemberMethod{JsiiMethod: "toLogGroup", GoMethod: "ToLogGroup"},
			_jsii_.MemberMethod{JsiiMethod: "toS3", GoMethod: "ToS3"},
		},
		func() interface{} {
			return &jsiiProxy_CfnEnvironmentBackendAccessLogs{}
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsDestProps",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsDestProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsFirehoseProps",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsFirehoseProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsLogGroupProps",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsLogGroupProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsOutputFormat)(nil)).Elem(),
		nil, // no members
		func() interface{} {
			return &jsiiProxy_CfnEnvironmentBackendAccessLogsOutputFormat{}
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat.Firehose",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsOutputFormat_Firehose)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentBackendAccessLogsOutputFormat_Firehose_PLAIN,
			"JSON": CfnEnvironmentBackendAccessLogsOutputFormat_Firehose_JSON,
			"RAW": CfnEnvironmentBackendAccessLogsOutputFormat_Firehose_RAW,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat.LogGroup",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsOutputFormat_LogGroup)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentBackendAccessLogsOutputFormat_LogGroup_PLAIN,
			"JSON": CfnEnvironmentBackendAccessLogsOutputFormat_LogGroup_JSON,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat.S3",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsOutputFormat_S3)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentBackendAccessLogsOutputFormat_S3_PLAIN,
			"JSON": CfnEnvironmentBackendAccessLogsOutputFormat_S3_JSON,
			"W3C": CfnEnvironmentBackendAccessLogsOutputFormat_S3_W3C,
			"PARQUET": CfnEnvironmentBackendAccessLogsOutputFormat_S3_PARQUET,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsRecordFields",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsRecordFields)(nil)).Elem(),
		map[string]interface{}{
			"TIMESTAMP": CfnEnvironmentBackendAccessLogsRecordFields_TIMESTAMP,
			"RESOURCE_ARN": CfnEnvironmentBackendAccessLogsRecordFields_RESOURCE_ARN,
			"EVENT_TIMESTAMP": CfnEnvironmentBackendAccessLogsRecordFields_EVENT_TIMESTAMP,
			"RESOURCE_ID": CfnEnvironmentBackendAccessLogsRecordFields_RESOURCE_ID,
			"REQUEST_ID": CfnEnvironmentBackendAccessLogsRecordFields_REQUEST_ID,
			"METHOD": CfnEnvironmentBackendAccessLogsRecordFields_METHOD,
			"PATH": CfnEnvironmentBackendAccessLogsRecordFields_PATH,
			"HOST": CfnEnvironmentBackendAccessLogsRecordFields_HOST,
			"STATUS_CODE": CfnEnvironmentBackendAccessLogsRecordFields_STATUS_CODE,
			"RESPONSE_BYTES": CfnEnvironmentBackendAccessLogsRecordFields_RESPONSE_BYTES,
			"PROTOCOL": CfnEnvironmentBackendAccessLogsRecordFields_PROTOCOL,
			"CLIENT_IP": CfnEnvironmentBackendAccessLogsRecordFields_CLIENT_IP,
			"REASON": CfnEnvironmentBackendAccessLogsRecordFields_REASON,
			"BRANCH_ARN": CfnEnvironmentBackendAccessLogsRecordFields_BRANCH_ARN,
			"BRANCH_ID": CfnEnvironmentBackendAccessLogsRecordFields_BRANCH_ID,
			"USER_AGENT": CfnEnvironmentBackendAccessLogsRecordFields_USER_AGENT,
			"REFERER": CfnEnvironmentBackendAccessLogsRecordFields_REFERER,
			"QUERY_STRING": CfnEnvironmentBackendAccessLogsRecordFields_QUERY_STRING,
			"REQUEST_BYTES": CfnEnvironmentBackendAccessLogsRecordFields_REQUEST_BYTES,
			"CONTENT_TYPE": CfnEnvironmentBackendAccessLogsRecordFields_CONTENT_TYPE,
			"TIME_TAKEN_MS": CfnEnvironmentBackendAccessLogsRecordFields_TIME_TAKEN_MS,
			"AUTH_METHOD": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_METHOD,
			"AUTH_RESULT": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_RESULT,
			"AUTH_ROLE": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_ROLE,
			"AUTH_USER_ID": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_USER_ID,
			"AUTH_AWS_PRINCIPAL": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_AWS_PRINCIPAL,
			"AUTH_API_KEY_ID": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_API_KEY_ID,
			"AUTH_TOKEN_ISSUER": CfnEnvironmentBackendAccessLogsRecordFields_AUTH_TOKEN_ISSUER,
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsS3Props",
		reflect.TypeOf((*CfnEnvironmentBackendAccessLogsS3Props)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogs",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogs)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "toDestination", GoMethod: "ToDestination"},
			_jsii_.MemberMethod{JsiiMethod: "toFirehose", GoMethod: "ToFirehose"},
			_jsii_.MemberMethod{JsiiMethod: "toLogGroup", GoMethod: "ToLogGroup"},
			_jsii_.MemberMethod{JsiiMethod: "toS3", GoMethod: "ToS3"},
		},
		func() interface{} {
			return &jsiiProxy_CfnEnvironmentDatabaseLogs{}
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsDestProps",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsDestProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsFirehoseProps",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsFirehoseProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsLogGroupProps",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsLogGroupProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsOutputFormat)(nil)).Elem(),
		nil, // no members
		func() interface{} {
			return &jsiiProxy_CfnEnvironmentDatabaseLogsOutputFormat{}
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat.Firehose",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsOutputFormat_Firehose)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentDatabaseLogsOutputFormat_Firehose_PLAIN,
			"JSON": CfnEnvironmentDatabaseLogsOutputFormat_Firehose_JSON,
			"RAW": CfnEnvironmentDatabaseLogsOutputFormat_Firehose_RAW,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat.LogGroup",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsOutputFormat_LogGroup)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentDatabaseLogsOutputFormat_LogGroup_PLAIN,
			"JSON": CfnEnvironmentDatabaseLogsOutputFormat_LogGroup_JSON,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat.S3",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsOutputFormat_S3)(nil)).Elem(),
		map[string]interface{}{
			"PLAIN": CfnEnvironmentDatabaseLogsOutputFormat_S3_PLAIN,
			"JSON": CfnEnvironmentDatabaseLogsOutputFormat_S3_JSON,
			"W3C": CfnEnvironmentDatabaseLogsOutputFormat_S3_W3C,
			"PARQUET": CfnEnvironmentDatabaseLogsOutputFormat_S3_PARQUET,
		},
	)
	_jsii_.RegisterEnum(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsRecordFields",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsRecordFields)(nil)).Elem(),
		map[string]interface{}{
			"TIMESTAMP": CfnEnvironmentDatabaseLogsRecordFields_TIMESTAMP,
			"RESOURCE_ID": CfnEnvironmentDatabaseLogsRecordFields_RESOURCE_ID,
			"DATABASE_NAME": CfnEnvironmentDatabaseLogsRecordFields_DATABASE_NAME,
			"ERROR_SEVERITY": CfnEnvironmentDatabaseLogsRecordFields_ERROR_SEVERITY,
			"SQL_STATE_CODE": CfnEnvironmentDatabaseLogsRecordFields_SQL_STATE_CODE,
			"EVENT_MESSAGE": CfnEnvironmentDatabaseLogsRecordFields_EVENT_MESSAGE,
			"USER_NAME": CfnEnvironmentDatabaseLogsRecordFields_USER_NAME,
			"CONNECTION_FROM": CfnEnvironmentDatabaseLogsRecordFields_CONNECTION_FROM,
			"SESSION_ID": CfnEnvironmentDatabaseLogsRecordFields_SESSION_ID,
			"BACKEND_TYPE": CfnEnvironmentDatabaseLogsRecordFields_BACKEND_TYPE,
			"COMMAND_TAG": CfnEnvironmentDatabaseLogsRecordFields_COMMAND_TAG,
			"QUERY_ID": CfnEnvironmentDatabaseLogsRecordFields_QUERY_ID,
			"TRANSACTION_ID": CfnEnvironmentDatabaseLogsRecordFields_TRANSACTION_ID,
			"APPLICATION_NAME": CfnEnvironmentDatabaseLogsRecordFields_APPLICATION_NAME,
			"BRANCH_ARN": CfnEnvironmentDatabaseLogsRecordFields_BRANCH_ARN,
			"BRANCH_ID": CfnEnvironmentDatabaseLogsRecordFields_BRANCH_ID,
			"REQUEST_ID": CfnEnvironmentDatabaseLogsRecordFields_REQUEST_ID,
			"TRACE_ID": CfnEnvironmentDatabaseLogsRecordFields_TRACE_ID,
			"DEPLOYMENT_ID": CfnEnvironmentDatabaseLogsRecordFields_DEPLOYMENT_ID,
			"BRANCH": CfnEnvironmentDatabaseLogsRecordFields_BRANCH,
			"RESOURCE_ARN": CfnEnvironmentDatabaseLogsRecordFields_RESOURCE_ARN,
			"EVENT_TIMESTAMP": CfnEnvironmentDatabaseLogsRecordFields_EVENT_TIMESTAMP,
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsS3Props",
		reflect.TypeOf((*CfnEnvironmentDatabaseLogsS3Props)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		reflect.TypeOf((*CfnEnvironmentLogsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "logDelivery", GoGetter: "LogDelivery"},
			_jsii_.MemberProperty{JsiiProperty: "logType", GoGetter: "LogType"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnEnvironmentLogsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
}
