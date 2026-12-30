package awss3


// Metric breakdown per Intelligent-Tiering access tiers.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   intAccessTiersProperty := &IntAccessTiersProperty{
//   	IsEnabled: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-intaccesstiers.html
//
type CfnStorageLensPropsMixin_IntAccessTiersProperty struct {
	// Specifies whether metric breakdown per Intelligent-Tiering access tiers is enabled or disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-intaccesstiers.html#cfn-s3-storagelens-intaccesstiers-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
}

