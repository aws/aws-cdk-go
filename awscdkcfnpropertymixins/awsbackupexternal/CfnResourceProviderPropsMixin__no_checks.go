//go:build no_runtime_type_checking

package awsbackupexternal

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnResourceProviderPropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnResourceProviderPropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnResourceProviderPropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnResourceProviderPropsMixinParameters(props *CfnResourceProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

