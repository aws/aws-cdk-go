package awss3files


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3files as s3files } from '@aws-cdk/cfn-property-mixins';
//   const expirationDataRuleProperty: s3files.CfnFileSystemPropsMixin.ExpirationDataRuleProperty = {
//     daysAfterLastAccess: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3files-filesystem-expirationdatarule.html
//
type CfnFileSystemPropsMixin_ExpirationDataRuleProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3files-filesystem-expirationdatarule.html#cfn-s3files-filesystem-expirationdatarule-daysafterlastaccess
	//
	DaysAfterLastAccess *float64 `field:"optional" json:"daysAfterLastAccess" yaml:"daysAfterLastAccess"`
}

