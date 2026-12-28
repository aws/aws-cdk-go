package awssupportauthz


// The grant definition: which actions on which resources, optionally constrained by time conditions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_supportauthz as supportauthz } from '@aws-cdk/cfn-property-mixins';
//
//   declare const allActions: any;
//   declare const allResourcesInRegion: any;
//   const permitProperty: supportauthz.CfnSupportPermitPropsMixin.PermitProperty = {
//     actions: {
//       actions: ['actions'],
//       allActions: allActions,
//     },
//     conditions: [{
//       allowAfter: 'allowAfter',
//       allowBefore: 'allowBefore',
//     }],
//     resources: {
//       allResourcesInRegion: allResourcesInRegion,
//       resources: ['resources'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-permit.html
//
type CfnSupportPermitPropsMixin_PermitProperty struct {
	// The set of actions a support permit grants.
	//
	// Exactly one of AllActions or Actions must be provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-permit.html#cfn-supportauthz-supportpermit-permit-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// Optional time-bound conditions (at most two).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-permit.html#cfn-supportauthz-supportpermit-permit-conditions
	//
	Conditions interface{} `field:"optional" json:"conditions" yaml:"conditions"`
	// The set of resources a support permit applies to.
	//
	// Exactly one of AllResourcesInRegion or Resources must be provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-permit.html#cfn-supportauthz-supportpermit-permit-resources
	//
	Resources interface{} `field:"optional" json:"resources" yaml:"resources"`
}

