package awsiam


// A mapping from a source key in the identity provider token to a target context key.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   contextProviderKeyDefinitionProperty := &ContextProviderKeyDefinitionProperty{
//   	SourceKey: jsii.String("sourceKey"),
//
//   	// the properties below are optional
//   	TargetKey: jsii.String("targetKey"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextproviderkeydefinition.html
//
type CfnOIDCProvider_ContextProviderKeyDefinitionProperty struct {
	// The key in the identity provider token.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextproviderkeydefinition.html#cfn-iam-oidcprovider-contextproviderkeydefinition-sourcekey
	//
	SourceKey *string `field:"required" json:"sourceKey" yaml:"sourceKey"`
	// The target context key the source key maps to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextproviderkeydefinition.html#cfn-iam-oidcprovider-contextproviderkeydefinition-targetkey
	//
	TargetKey *string `field:"optional" json:"targetKey" yaml:"targetKey"`
}

