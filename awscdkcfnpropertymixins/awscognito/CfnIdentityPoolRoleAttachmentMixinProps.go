package awscognito


// Properties for CfnIdentityPoolRoleAttachmentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var roles interface{}
//
//   cfnIdentityPoolRoleAttachmentMixinProps := &CfnIdentityPoolRoleAttachmentMixinProps{
//   	IdentityPoolId: jsii.String("identityPoolId"),
//   	RoleMappings: map[string]interface{}{
//   		"roleMappingsKey": &RoleMappingProperty{
//   			AmbiguousRoleResolution: jsii.String("ambiguousRoleResolution"),
//   			IdentityProvider: jsii.String("identityProvider"),
//   			RulesConfiguration: &RulesConfigurationTypeProperty{
//   				Rules: &[]interface{}{
//   					&MappingRuleProperty{
//   						Claim: jsii.String("claim"),
//   						MatchType: jsii.String("matchType"),
//   						RoleArn: jsii.String("roleArn"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   			},
//   			Type: jsii.String("type"),
//   		},
//   	},
//   	Roles: roles,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-identitypoolroleattachment.html
//
type CfnIdentityPoolRoleAttachmentMixinProps struct {
	// An identity pool ID in the format `REGION:GUID` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-identitypoolroleattachment.html#cfn-cognito-identitypoolroleattachment-identitypoolid
	//
	IdentityPoolId interface{} `field:"optional" json:"identityPoolId" yaml:"identityPoolId"`
	// How users for a specific identity provider are mapped to roles.
	//
	// This is a string to the `RoleMapping` object map. The string identifies the identity provider. For example: `graph.facebook.com` or `cognito-idp.us-east-1.amazonaws.com/us-east-1_abcdefghi:app_client_id` .
	//
	// If the `IdentityProvider` field isn't provided in this object, the string is used as the identity provider name.
	//
	// For more information, see the [RoleMapping property](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-identitypoolroleattachment-rolemapping.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-identitypoolroleattachment.html#cfn-cognito-identitypoolroleattachment-rolemappings
	//
	RoleMappings interface{} `field:"optional" json:"roleMappings" yaml:"roleMappings"`
	// The map of the roles associated with this pool.
	//
	// For a given role, the key is either "authenticated" or "unauthenticated". The value is the role ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-identitypoolroleattachment.html#cfn-cognito-identitypoolroleattachment-roles
	//
	Roles interface{} `field:"optional" json:"roles" yaml:"roles"`
}

