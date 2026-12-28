package awsredshift


// The S3 Access Grants scope.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshift as redshift } from '@aws-cdk/cfn-property-mixins';
//   const readWriteAccessProperty: redshift.CfnRedshiftIdcApplicationPropsMixin.ReadWriteAccessProperty = {
//     authorization: 'authorization',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-readwriteaccess.html
//
type CfnRedshiftIdcApplicationPropsMixin_ReadWriteAccessProperty struct {
	// Determines whether the read/write scope is enabled or disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-readwriteaccess.html#cfn-redshift-redshiftidcapplication-readwriteaccess-authorization
	//
	Authorization *string `field:"optional" json:"authorization" yaml:"authorization"`
}

