package awssecurityhub


// Properties for CfnHubV2PropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnHubV2MixinProps := &CfnHubV2MixinProps{
//   	NetworkScanning: &NetworkScanningProperty{
//   		Status: jsii.String("status"),
//   	},
//   	SecurityHubPlan: jsii.String("securityHubPlan"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-hubv2.html
//
type CfnHubV2MixinProps struct {
	// Configuration for the Network Scanning opt-in feature of Security Hub V2.
	//
	// Network Scanning is available in the AWS commercial and AWS GovCloud (US) partitions only; specifying this property in another partition, such as China, fails. This property is desired state: if you remove it from a stack that previously set it, the feature is disabled. If a stack has never set it, the feature is left as-is. A rollback enables it again when the restored template declares it ENABLED, unless an organization policy or the account's current Security Hub configuration prevents it, and leaves it as-is when no template declared it. Network Scanning requires Security Hub V2 to be enabled in the same account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-hubv2.html#cfn-securityhub-hubv2-networkscanning
	//
	NetworkScanning interface{} `field:"optional" json:"networkScanning" yaml:"networkScanning"`
	// The Security Hub plan for this account and Region: SECURITYHUB or SECURITYHUB_ESSENTIALS.
	//
	// Available only in the AWS commercial partition. If you omit this property, CloudFormation doesn't change the plan, except that a rollback can restore SECURITYHUB_ESSENTIALS when the restored template sets NetworkScanning to ENABLED. A new hub uses SECURITYHUB_ESSENTIALS unless an organization policy sets a different plan, in which case you must specify that plan. SECURITYHUB doesn't support Network Scanning: changing to SECURITYHUB disables it, and you can't set NetworkScanning to ENABLED with SECURITYHUB.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-hubv2.html#cfn-securityhub-hubv2-securityhubplan
	//
	SecurityHubPlan *string `field:"optional" json:"securityHubPlan" yaml:"securityHubPlan"`
	// The tags to add to the hub V2 resource when you enable Security Hub CSPM.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-hubv2.html#cfn-securityhub-hubv2-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

