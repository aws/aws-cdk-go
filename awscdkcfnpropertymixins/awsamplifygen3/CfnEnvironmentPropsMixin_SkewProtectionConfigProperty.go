package awsamplifygen3


// Skew protection settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   skewProtectionConfigProperty := &SkewProtectionConfigProperty{
//   	CookieMaxAgeSeconds: jsii.Number(123),
//   	Status: jsii.String("status"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-skewprotectionconfig.html
//
type CfnEnvironmentPropsMixin_SkewProtectionConfigProperty struct {
	// The maximum age of the skew protection cookie, in seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-skewprotectionconfig.html#cfn-amplifygen3-environment-skewprotectionconfig-cookiemaxageseconds
	//
	CookieMaxAgeSeconds *float64 `field:"optional" json:"cookieMaxAgeSeconds" yaml:"cookieMaxAgeSeconds"`
	// Whether skew protection is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-skewprotectionconfig.html#cfn-amplifygen3-environment-skewprotectionconfig-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

