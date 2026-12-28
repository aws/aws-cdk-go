package awssupportauthz


// The set of actions a support permit grants.
//
// Exactly one of AllActions or Actions must be provided.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_supportauthz as supportauthz } from '@aws-cdk/cfn-property-mixins';
//
//   declare const allActions: any;
//   const actionSetProperty: supportauthz.CfnSupportPermitPropsMixin.ActionSetProperty = {
//     actions: ['actions'],
//     allActions: allActions,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-actionset.html
//
type CfnSupportPermitPropsMixin_ActionSetProperty struct {
	// An explicit list of actions to grant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-actionset.html#cfn-supportauthz-supportpermit-actionset-actions
	//
	Actions *[]*string `field:"optional" json:"actions" yaml:"actions"`
	// Grants all actions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-actionset.html#cfn-supportauthz-supportpermit-actionset-allactions
	//
	AllActions interface{} `field:"optional" json:"allActions" yaml:"allActions"`
}

