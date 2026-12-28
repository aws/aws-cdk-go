package awssecurityhub


// Properties for CfnDelegatedAdminPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnDelegatedAdminMixinProps: securityhub.CfnDelegatedAdminMixinProps = {
//     adminAccountId: 'adminAccountId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-delegatedadmin.html
//
type CfnDelegatedAdminMixinProps struct {
	// The AWS account identifier of the account to designate as the Security Hub CSPM administrator account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-delegatedadmin.html#cfn-securityhub-delegatedadmin-adminaccountid
	//
	AdminAccountId *string `field:"optional" json:"adminAccountId" yaml:"adminAccountId"`
}

