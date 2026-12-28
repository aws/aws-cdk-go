package awssecurityagent


// Represents HTTP route verification details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const httpVerificationProperty: securityagent.CfnTargetDomainPropsMixin.HttpVerificationProperty = {
//     routePath: 'routePath',
//     token: 'token',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-targetdomain-httpverification.html
//
type CfnTargetDomainPropsMixin_HttpVerificationProperty struct {
	// Route path where verification token should be placed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-targetdomain-httpverification.html#cfn-securityagent-targetdomain-httpverification-routepath
	//
	RoutePath *string `field:"optional" json:"routePath" yaml:"routePath"`
	// Token used to verify domain ownership.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-targetdomain-httpverification.html#cfn-securityagent-targetdomain-httpverification-token
	//
	Token *string `field:"optional" json:"token" yaml:"token"`
}

