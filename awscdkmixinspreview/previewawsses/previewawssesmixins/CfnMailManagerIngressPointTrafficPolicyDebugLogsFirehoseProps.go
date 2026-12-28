package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerIngressPointTrafficPolicyDebugLogsFirehoseProps: ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsFirehoseProps = {
//     outputFormat: ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerIngressPointTrafficPolicyDebugLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnMailManagerIngressPointTrafficPolicyDebugLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

