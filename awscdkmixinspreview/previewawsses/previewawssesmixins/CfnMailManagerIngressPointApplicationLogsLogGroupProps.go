package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerIngressPointApplicationLogsLogGroupProps: ses_mixins.CfnMailManagerIngressPointApplicationLogsLogGroupProps = {
//     outputFormat: ses_mixins.CfnMailManagerIngressPointApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [ses_mixins.CfnMailManagerIngressPointApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerIngressPointApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnMailManagerIngressPointApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerIngressPointApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

