package awsamplifygen3


// Web hosting settings for the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   environmentWebProperty := &EnvironmentWebProperty{
//   	AccessLogConfig: &AccessLogConfigProperty{
//   		CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   			Status: jsii.String("status"),
//
//   			// the properties below are optional
//   			LogGroupArn: jsii.String("logGroupArn"),
//   			SamplingRate: jsii.Number(123),
//   		},
//   		S3Config: &AccessLogS3ConfigProperty{
//   			Status: jsii.String("status"),
//
//   			// the properties below are optional
//   			BucketArn: jsii.String("bucketArn"),
//   			SamplingRate: jsii.Number(123),
//   		},
//   	},
//   	EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   		RoutingMode: jsii.String("routingMode"),
//   	},
//   	SkewProtectionConfig: &SkewProtectionConfigProperty{
//   		CookieMaxAgeSeconds: jsii.Number(123),
//   		Status: jsii.String("status"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentweb.html
//
type CfnEnvironment_EnvironmentWebProperty struct {
	// Access log delivery settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentweb.html#cfn-amplifygen3-environment-environmentweb-accesslogconfig
	//
	AccessLogConfig interface{} `field:"optional" json:"accessLogConfig" yaml:"accessLogConfig"`
	// How the environment alias routes traffic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentweb.html#cfn-amplifygen3-environment-environmentweb-environmentaliasconfig
	//
	EnvironmentAliasConfig interface{} `field:"optional" json:"environmentAliasConfig" yaml:"environmentAliasConfig"`
	// Skew protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentweb.html#cfn-amplifygen3-environment-environmentweb-skewprotectionconfig
	//
	SkewProtectionConfig interface{} `field:"optional" json:"skewProtectionConfig" yaml:"skewProtectionConfig"`
}

