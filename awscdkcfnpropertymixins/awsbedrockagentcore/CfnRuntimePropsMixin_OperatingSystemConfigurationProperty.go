package awsbedrockagentcore


// Operating system configuration for the agent runtime.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   operatingSystemConfigurationProperty := &OperatingSystemConfigurationProperty{
//   	Linux: &LinuxOperatingSystemConfigurationProperty{
//   		PrivilegeMode: jsii.String("privilegeMode"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-operatingsystemconfiguration.html
//
type CfnRuntimePropsMixin_OperatingSystemConfigurationProperty struct {
	// Linux-specific operating system configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-operatingsystemconfiguration.html#cfn-bedrockagentcore-runtime-operatingsystemconfiguration-linux
	//
	Linux interface{} `field:"optional" json:"linux" yaml:"linux"`
}

