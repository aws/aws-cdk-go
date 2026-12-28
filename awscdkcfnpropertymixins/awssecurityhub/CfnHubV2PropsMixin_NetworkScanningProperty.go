package awssecurityhub


// Configuration for the Network Scanning opt-in feature of Security Hub V2.
//
// Network Scanning is available in the AWS commercial and AWS GovCloud (US) partitions only; specifying this property in another partition, such as China, fails. This property is desired state: if you remove it from a stack that previously set it, the feature is disabled. If a stack has never set it, the feature is left as-is. A rollback enables it again when the restored template declares it ENABLED, unless an organization policy or the account's current Security Hub configuration prevents it, and leaves it as-is when no template declared it. Network Scanning requires Security Hub V2 to be enabled in the same account and Region.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const networkScanningProperty: securityhub.CfnHubV2PropsMixin.NetworkScanningProperty = {
//     status: 'status',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-hubv2-networkscanning.html
//
type CfnHubV2PropsMixin_NetworkScanningProperty struct {
	// Whether the Network Scanning feature is enabled for this account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-hubv2-networkscanning.html#cfn-securityhub-hubv2-networkscanning-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

