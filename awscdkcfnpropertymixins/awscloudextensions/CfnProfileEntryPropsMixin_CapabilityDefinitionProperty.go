package awscloudextensions


// The definition for a requested capability.
//
// Exactly one member is set, indicating the capability type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   capabilityDefinitionProperty := &CapabilityDefinitionProperty{
//   	Aws: &AwsProperty{
//   		Services: map[string][]*string{
//   			"servicesKey": []*string{
//   				jsii.String("services"),
//   			},
//   		},
//   	},
//   	Exec: &ExecProperty{
//   		Args: &[]*string{
//   			jsii.String("args"),
//   		},
//   		Command: jsii.String("command"),
//   		TimeoutInSeconds: jsii.Number(123),
//   	},
//   	Filesystem: &FilesystemProperty{
//   		AccessMode: jsii.String("accessMode"),
//   		CreateMode: jsii.String("createMode"),
//   		Directory: jsii.String("directory"),
//   		Paths: &[]*string{
//   			jsii.String("paths"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-capabilitydefinition.html
//
type CfnProfileEntryPropsMixin_CapabilityDefinitionProperty struct {
	// Permission to call AWS service APIs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-capabilitydefinition.html#cfn-cloudextensions-profileentry-capabilitydefinition-aws
	//
	Aws interface{} `field:"optional" json:"aws" yaml:"aws"`
	// Permission to execute a host command.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-capabilitydefinition.html#cfn-cloudextensions-profileentry-capabilitydefinition-exec
	//
	Exec interface{} `field:"optional" json:"exec" yaml:"exec"`
	// Access to the host filesystem.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-capabilitydefinition.html#cfn-cloudextensions-profileentry-capabilitydefinition-filesystem
	//
	Filesystem interface{} `field:"optional" json:"filesystem" yaml:"filesystem"`
}

