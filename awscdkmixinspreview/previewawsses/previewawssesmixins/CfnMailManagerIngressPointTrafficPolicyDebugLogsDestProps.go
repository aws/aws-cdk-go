package previewawssesmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ses_mixins } from '@aws-cdk/mixins-preview/aws-ses';
//   const cfnMailManagerIngressPointTrafficPolicyDebugLogsDestProps: ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsDestProps = {
//     recordFields: [ses_mixins.CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnMailManagerIngressPointTrafficPolicyDebugLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnMailManagerIngressPointTrafficPolicyDebugLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

