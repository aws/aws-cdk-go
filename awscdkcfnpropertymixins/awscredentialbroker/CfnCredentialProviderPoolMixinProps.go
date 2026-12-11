package awscredentialbroker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnCredentialProviderPoolPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var serviceManaged interface{}
//
//   cfnCredentialProviderPoolMixinProps := &CfnCredentialProviderPoolMixinProps{
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		CustomerManaged: &CustomerManagedEncryptionProperty{
//   			KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   		},
//   		ServiceManaged: serviceManaged,
//   	},
//   	IdentityCenterConfiguration: &IdentityCenterConfigurationProperty{
//   		IdcInstanceArn: jsii.String("idcInstanceArn"),
//   	},
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html
//
type CfnCredentialProviderPoolMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html#cfn-credentialbroker-credentialproviderpool-encryptionconfiguration
	//
	EncryptionConfiguration interface{} `field:"optional" json:"encryptionConfiguration" yaml:"encryptionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html#cfn-credentialbroker-credentialproviderpool-identitycenterconfiguration
	//
	IdentityCenterConfiguration interface{} `field:"optional" json:"identityCenterConfiguration" yaml:"identityCenterConfiguration"`
	// The name of a credential provider pool.
	//
	// Must be unique among the pools that currently exist in
	// your account, and can be changed after creation with UpdateCredentialProviderPool. A deleted
	// pool's name becomes available for reuse.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html#cfn-credentialbroker-credentialproviderpool-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// An array of key-value pairs to apply to this resource.
	//
	// You can specify up to 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html#cfn-credentialbroker-credentialproviderpool-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

