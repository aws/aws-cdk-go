package awsredshift


// A list of scopes set up for S3 Access Grants integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshift as redshift } from '@aws-cdk/cfn-property-mixins';
//   const s3AccessGrantsScopeUnionProperty: redshift.CfnRedshiftIdcApplicationPropsMixin.S3AccessGrantsScopeUnionProperty = {
//     readWriteAccess: {
//       authorization: 'authorization',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-s3accessgrantsscopeunion.html
//
type CfnRedshiftIdcApplicationPropsMixin_S3AccessGrantsScopeUnionProperty struct {
	// The S3 Access Grants scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshift-redshiftidcapplication-s3accessgrantsscopeunion.html#cfn-redshift-redshiftidcapplication-s3accessgrantsscopeunion-readwriteaccess
	//
	ReadWriteAccess interface{} `field:"optional" json:"readWriteAccess" yaml:"readWriteAccess"`
}

