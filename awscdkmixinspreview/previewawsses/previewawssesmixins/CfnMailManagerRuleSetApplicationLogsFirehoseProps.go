package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerRuleSetApplicationLogsFirehoseProps: ses_mixins.CfnMailManagerRuleSetApplicationLogsFirehoseProps = {
//     outputFormat: ses_mixins.CfnMailManagerRuleSetApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [ses_mixins.CfnMailManagerRuleSetApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerRuleSetApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnMailManagerRuleSetApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerRuleSetApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

