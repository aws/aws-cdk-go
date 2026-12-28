package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerIngressPointTrafficPolicyDebugLogsLogGroupProps: ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsLogGroupProps = {
//     outputFormat: ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerIngressPointTrafficPolicyDebugLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnMailManagerIngressPointTrafficPolicyDebugLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

