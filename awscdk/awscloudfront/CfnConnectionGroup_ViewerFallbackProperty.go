package awscloudfront


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   viewerFallbackProperty := &ViewerFallbackProperty{
//   	DistributionId: jsii.String("distributionId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-connectiongroup-viewerfallback.html
//
type CfnConnectionGroup_ViewerFallbackProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-connectiongroup-viewerfallback.html#cfn-cloudfront-connectiongroup-viewerfallback-distributionid
	//
	DistributionId *string `field:"required" json:"distributionId" yaml:"distributionId"`
}

