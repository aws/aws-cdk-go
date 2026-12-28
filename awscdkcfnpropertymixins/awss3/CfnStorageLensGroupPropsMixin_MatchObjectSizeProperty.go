package awss3


// This resource filters objects that match the specified object size range.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const matchObjectSizeProperty: s3.CfnStorageLensGroupPropsMixin.MatchObjectSizeProperty = {
//     bytesGreaterThan: 123,
//     bytesLessThan: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelensgroup-matchobjectsize.html
//
type CfnStorageLensGroupPropsMixin_MatchObjectSizeProperty struct {
	// This property specifies the minimum object size in bytes.
	//
	// The value must be a positive number, greater than 0 and less than 5 TB.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelensgroup-matchobjectsize.html#cfn-s3-storagelensgroup-matchobjectsize-bytesgreaterthan
	//
	BytesGreaterThan *float64 `field:"optional" json:"bytesGreaterThan" yaml:"bytesGreaterThan"`
	// This property specifies the maximum object size in bytes.
	//
	// The value must be a positive number, greater than the minimum object size and less than 5 TB.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelensgroup-matchobjectsize.html#cfn-s3-storagelensgroup-matchobjectsize-byteslessthan
	//
	BytesLessThan *float64 `field:"optional" json:"bytesLessThan" yaml:"bytesLessThan"`
}

