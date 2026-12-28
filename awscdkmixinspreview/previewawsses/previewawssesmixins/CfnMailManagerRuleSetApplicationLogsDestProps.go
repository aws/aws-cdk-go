package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerRuleSetApplicationLogsDestProps: ses_mixins.CfnMailManagerRuleSetApplicationLogsDestProps = {
//     recordFields: [ses_mixins.CfnMailManagerRuleSetApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerRuleSetApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerRuleSetApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

