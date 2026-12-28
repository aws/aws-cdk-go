package awssagemaker


// A list of user groups that exist in your OIDC Identity Provider (IdP).
//
// One to ten groups can be used to create a single private work team. When you add a user group to the list of `Groups` , you can add that user group to one or more private work teams. If you add a user group to a private work team, all workers in that user group are added to the work team.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const oidcMemberDefinitionProperty: sagemaker.CfnWorkteamPropsMixin.OidcMemberDefinitionProperty = {
//     oidcGroups: ['oidcGroups'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-workteam-oidcmemberdefinition.html
//
type CfnWorkteamPropsMixin_OidcMemberDefinitionProperty struct {
	// A list of OIDC group names whose members will be part of this workteam.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-workteam-oidcmemberdefinition.html#cfn-sagemaker-workteam-oidcmemberdefinition-oidcgroups
	//
	OidcGroups *[]*string `field:"optional" json:"oidcGroups" yaml:"oidcGroups"`
}

