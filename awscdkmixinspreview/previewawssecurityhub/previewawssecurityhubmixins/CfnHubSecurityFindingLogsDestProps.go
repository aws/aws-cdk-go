package previewawssecurityhubmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as securityhub_mixins } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const cfnHubSecurityFindingLogsDestProps: securityhub_mixins.CfnHubSecurityFindingLogsDestProps = {
//     recordFields: [securityhub_mixins.CfnHubSecurityFindingLogsRecordFields.EVENT],
//   };
//
// Experimental.
type CfnHubSecurityFindingLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnHubSecurityFindingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

