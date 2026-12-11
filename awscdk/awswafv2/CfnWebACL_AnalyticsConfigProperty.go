package awswafv2


// Configures whether AWS WAF may store request logs for this web ACL outside its origin Region for analytics.
//
// Omit to use the default for the scope.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   analyticsConfigProperty := &AnalyticsConfigProperty{
//   	Mode: jsii.String("mode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-analyticsconfig.html
//
type CfnWebACL_AnalyticsConfigProperty struct {
	// CROSS_REGION allows cross-Region storage;
	//
	// DISABLED prevents it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-analyticsconfig.html#cfn-wafv2-webacl-analyticsconfig-mode
	//
	Mode *string `field:"required" json:"mode" yaml:"mode"`
}

