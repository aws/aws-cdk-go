package awsbedrockagentcore


// Linux-specific operating system configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   linuxOperatingSystemConfigurationProperty := &LinuxOperatingSystemConfigurationProperty{
//   	PrivilegeMode: jsii.String("privilegeMode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-linuxoperatingsystemconfiguration.html
//
type CfnRuntimePropsMixin_LinuxOperatingSystemConfigurationProperty struct {
	// The privilege mode for the operating system.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-linuxoperatingsystemconfiguration.html#cfn-bedrockagentcore-runtime-linuxoperatingsystemconfiguration-privilegemode
	//
	PrivilegeMode *string `field:"optional" json:"privilegeMode" yaml:"privilegeMode"`
}

