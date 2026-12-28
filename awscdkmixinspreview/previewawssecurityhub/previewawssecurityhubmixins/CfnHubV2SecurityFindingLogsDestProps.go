package previewawssecurityhubmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as securityhub_mixins } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const cfnHubV2SecurityFindingLogsDestProps: securityhub_mixins.CfnHubV2SecurityFindingLogsDestProps = {
//     recordFields: [securityhub_mixins.CfnHubV2SecurityFindingLogsRecordFields.EVENT],
//   };
//
// Experimental.
type CfnHubV2SecurityFindingLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnHubV2SecurityFindingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

