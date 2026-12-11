package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnManagedApi`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnManagedApiProps := &CfnManagedApiProps{
//   	ApiSignature: &ApiSignatureProperty{
//   		Hostname: jsii.String("hostname"),
//   		Method: jsii.String("method"),
//   		Path: jsii.String("path"),
//   		Port: jsii.Number(123),
//   		ResourceArn: jsii.String("resourceArn"),
//   	},
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-managedapi.html
//
type CfnManagedApiProps struct {
	// Identifies a discovered API by its source resource, method, hostname, port, and path.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-managedapi.html#cfn-apiportal-managedapi-apisignature
	//
	ApiSignature interface{} `field:"required" json:"apiSignature" yaml:"apiSignature"`
	// The tags associated with the managed API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-managedapi.html#cfn-apiportal-managedapi-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

