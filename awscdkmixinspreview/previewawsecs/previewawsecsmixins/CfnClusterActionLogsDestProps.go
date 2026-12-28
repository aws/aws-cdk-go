package previewawsecsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ecs_mixins } from '@aws-cdk/mixins-preview/aws-ecs';
//   const cfnClusterActionLogsDestProps: ecs_mixins.CfnClusterActionLogsDestProps = {
//     recordFields: [ecs_mixins.CfnClusterActionLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterActionLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterActionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

