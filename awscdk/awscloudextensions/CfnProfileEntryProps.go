package awscloudextensions

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnProfileEntry`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var runtimeCredentials interface{}
//   var settings interface{}
//
//   cfnProfileEntryProps := &CfnProfileEntryProps{
//   	ExtensionId: jsii.String("extensionId"),
//   	ProfileId: jsii.String("profileId"),
//
//   	// the properties below are optional
//   	Approve: &[]*string{
//   		jsii.String("approve"),
//   	},
//   	Description: jsii.String("description"),
//   	ExecutionRole: jsii.String("executionRole"),
//   	Interfaces: &[]interface{}{
//   		&InterfaceProperty{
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
//   				BasePath: jsii.String("basePath"),
//   			},
//   			InterfaceId: jsii.String("interfaceId"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	Settings: settings,
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	VersionPolicy: &VersionPolicyProperty{
//   		UpdateStrategy: jsii.String("updateStrategy"),
//   		VersionSelector: jsii.String("versionSelector"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html
//
type CfnProfileEntryProps struct {
	// The identifier of the extension this entry references, in the form namespace:name, such as aws:parameterstore.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-extensionid
	//
	ExtensionId *string `field:"required" json:"extensionId" yaml:"extensionId"`
	// The identifier of the profile this entry belongs to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-profileid
	//
	ProfileId *string `field:"required" json:"profileId" yaml:"profileId"`
	// The capability paths to approve.
	//
	// Each must name a capability the extension declares, and every required capability must be approved. The list replaces any earlier approvals.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-approve
	//
	Approve *[]*string `field:"optional" json:"approve" yaml:"approve"`
	// A description of the entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The IAM role the extension assumes when calling AWS services.
	//
	// When omitted, the entry uses the profile default.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-executionrole
	//
	ExecutionRole *string `field:"optional" json:"executionRole" yaml:"executionRole"`
	// Options for the interfaces the extension declares, one item per interface id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-interfaces
	//
	Interfaces interface{} `field:"optional" json:"interfaces" yaml:"interfaces"`
	// The name of the entry, unique within its profile.
	//
	// Defaults to the name of the extension.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The setting values to use for this extension, as free-form JSON.
	//
	// Keys are the extension's setting ids and the values are validated against the extension's settings definitions. Not returned by the service; see EffectiveSettings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
	// Tags to assign to the profile entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Controls which extension version this entry tracks and how it adopts new releases.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudextensions-profileentry.html#cfn-cloudextensions-profileentry-versionpolicy
	//
	VersionPolicy interface{} `field:"optional" json:"versionPolicy" yaml:"versionPolicy"`
}

