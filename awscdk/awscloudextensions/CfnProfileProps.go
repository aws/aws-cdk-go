package awscloudextensions

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnProfile`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var runtimeCredentials interface{}
//
//   cfnProfileProps := &CfnProfileProps{
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   	ExtensionDefaults: &ExtensionDefaultsProperty{
//   		ExecutionRole: jsii.String("executionRole"),
//   		InterfaceDefaults: &InterfaceDefaultsProperty{
//   			Http: &HttpProperty{
//   				Authentication: &AuthenticationProperty{
//   					ExtensionKey: &ExtensionKeyProperty{
//   						AccessKeyId: jsii.String("accessKeyId"),
//   						SecretKey: &SecretKeyProperty{
//   							Literal: jsii.String("literal"),
//   							Reference: jsii.String("reference"),
//   						},
//   					},
//   					None: jsii.Boolean(false),
//   					RuntimeCredentials: runtimeCredentials,
//   				},
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profile.html
//
type CfnProfileProps struct {
	// The profile name, unique in the account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profile.html#cfn-cloudextensions-profile-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// A human-readable description of the profile's purpose or target environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profile.html#cfn-cloudextensions-profile-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Defaults for the entries in this profile.
	//
	// An entry inherits each default it does not set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profile.html#cfn-cloudextensions-profile-extensiondefaults
	//
	ExtensionDefaults interface{} `field:"optional" json:"extensionDefaults" yaml:"extensionDefaults"`
	// Tags to assign to the profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profile.html#cfn-cloudextensions-profile-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

