package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerRuleSetApplicationLogsLogGroupProps: ses_mixins.CfnMailManagerRuleSetApplicationLogsLogGroupProps = {
//     outputFormat: ses_mixins.CfnMailManagerRuleSetApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [ses_mixins.CfnMailManagerRuleSetApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerRuleSetApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnMailManagerRuleSetApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerRuleSetApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

