package awsredshift


// The Lake Formation scope.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshift as redshift } from '@aws-cdk/cfn-property-mixins';
//   const lakeFormationQueryProperty: redshift.CfnRedshiftIdcApplicationPropsMixin.LakeFormationQueryProperty = {
//     authorization: 'authorization',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-lakeformationquery.html
//
type CfnRedshiftIdcApplicationPropsMixin_LakeFormationQueryProperty struct {
	// Determines whether the query scope is enabled or disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-lakeformationquery.html#cfn-redshift-redshiftidcapplication-lakeformationquery-authorization
	//
	Authorization *string `field:"optional" json:"authorization" yaml:"authorization"`
}

