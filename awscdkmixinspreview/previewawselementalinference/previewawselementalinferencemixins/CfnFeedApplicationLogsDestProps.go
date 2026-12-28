package previewawselementalinferencemixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elementalinference_mixins } from '@aws-cdk/mixins-preview/aws-elementalinference';
//   const cfnFeedApplicationLogsDestProps: elementalinference_mixins.CfnFeedApplicationLogsDestProps = {
//     recordFields: [elementalinference_mixins.CfnFeedApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFeedApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFeedApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

